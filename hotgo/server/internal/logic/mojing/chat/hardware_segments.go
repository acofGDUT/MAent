package chat

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

// Compute boundaries before pagination. Owner filtering applies to both text and
// images, and bindings have independent timelines. IDs come from immutable event
// identities, never from the history projection's changing row_number().
const hardwareSegmentsCTE = `
with events as (
    select 'agent-message:' || m.message_id as message_id,
           m.session_id, coalesce(m.binding_id::text, '') as binding_id,
           m.role as sender_type,
           case when m.message_type in ('user_message', 'assistant_reply') then 'text'
                else m.message_type end as message_type,
           coalesce(m.text_content, '') as content, '' as image_url,
           m.created_at, 0 as event_kind, m.seq as internal_seq
    from agent.agent_messages m
    join agent.agent_sessions s on s.session_id = m.session_id and s.deleted = false
    where m.owner_user_id::text = $1 and m.deleted = false
      and m.session_id like 'main:%' and m.role in ('user', 'assistant')
      and coalesce(m.message_type, 'text') in ('text', 'voice', 'user_message', 'assistant_reply')
      and coalesce(m.visible_to_user, true) = true
      and nullif(btrim(coalesce(m.text_content, '')), '') is not null
    union all
    select 'agent-media:' || a.media_id, a.session_id,
           coalesce(a.binding_id::text, ''), 'user', 'image', '', a.media_url,
           a.created_at, 1, 0::bigint
    from agent.agent_media_assets a
    join agent.agent_sessions s on s.session_id = a.session_id and s.deleted = false
    where a.owner_user_id::text = $1 and a.deleted = false
      and a.session_id like 'main:%' and a.media_type = 'image'
      and nullif(a.media_url, '') is not null
), activity as (
    select events.*, lag(created_at) over (
        partition by split_part(session_id, ':', 2), binding_id
        order by created_at, event_kind, internal_seq, message_id
    ) as previous_at
    from events
), numbered as (
    select activity.*,
        sum(case when previous_at is null or created_at - previous_at >= interval '2 hours'
                 then 1 else 0 end) over w as segment_number,
        sum(case when sender_type = 'user' and message_type <> 'image'
                 then 1 else 0 end) over w as turn_number
    from activity
    window w as (partition by split_part(session_id, ':', 2), binding_id
        order by created_at, event_kind, internal_seq, message_id rows unbounded preceding)
), identified as (
    select numbered.*,
        first_value(message_id) over (
            partition by split_part(session_id, ':', 2), binding_id, segment_number
            order by case when sender_type = 'user' and message_type <> 'image' then 0
                          when sender_type = 'assistant' then 1 else 2 end,
                     created_at, event_kind, internal_seq, message_id
        ) as segment_id,
        first_value(session_id) over (
            partition by split_part(session_id, ':', 2), binding_id, segment_number
            order by case when sender_type = 'user' and message_type <> 'image' then 0
                          when sender_type = 'assistant' then 1 else 2 end,
                     created_at, event_kind, internal_seq, message_id
        ) as segment_session_id,
        first_value(message_id) over (
            partition by split_part(session_id, ':', 2), binding_id, segment_number, turn_number
            order by created_at, event_kind, internal_seq, message_id
        ) as turn_id
    from numbered
), labelled as (
    select identified.*, first_value(turn_id) over (
        partition by segment_id
        order by created_at desc, event_kind desc, internal_seq desc, message_id desc
    ) as latest_turn_id
    from identified
), segments as (
    select segment_id, segment_session_id as session_id, binding_id, latest_turn_id,
        min(created_at) as started_at, max(created_at) as ended_at,
        count(*) as message_count,
        count(*) filter (where sender_type = 'user' and message_type <> 'image') as round_count,
        (array_agg(content order by created_at desc, event_kind desc, internal_seq desc, message_id desc)
            filter (where sender_type = 'assistant'))[1] as preview,
        count(*) filter (where turn_id <> latest_turn_id) as previous_message_count,
        count(*) filter (where turn_id <> latest_turn_id and sender_type = 'user' and message_type <> 'image') as previous_round_count,
        max(created_at) filter (where turn_id <> latest_turn_id) as previous_ended_at,
        (array_agg(content order by created_at desc, event_kind desc, internal_seq desc, message_id desc)
            filter (where turn_id <> latest_turn_id and sender_type = 'assistant'))[1] as previous_preview
    from labelled
    group by segment_id, segment_session_id, binding_id, latest_turn_id
)
`

func hardwareHistoryPageSize(size int) int {
	if size <= 0 {
		return 20
	}
	if size > 100 {
		return 100
	}
	return size
}

// ListHardwareSegments returns compact cards plus only the requested session's
// latest turn. Merely reopening the app does not create a conversation boundary.
func (s *sMojingChat) ListHardwareSegments(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	return s.listHardwareSegmentsForUser(ctx, auth.UserID, req)
}

func (s *sMojingChat) listHardwareSegmentsForUser(ctx context.Context, userID string, req g.Map) (g.Map, error) {
	size := hardwareHistoryPageSize(shared.IntField(req, "page_size"))
	before := shared.StringField(req, "before")
	rows, err := mojingdb.DB().GetAll(ctx, hardwareSegmentsCTE+`
        select * from segments
        where ($2 = '' or (started_at, segment_id) < (
            select started_at, segment_id from segments where segment_id = $2
        ))
        order by started_at desc, segment_id desc limit $3
    `, userID, before, size+1)
	if err != nil {
		return nil, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	now := time.Now().UTC()
	list := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		list = append(list, g.Map{
			"segment_id": row["segment_id"].String(), "session_id": row["session_id"].String(),
			"started_at": shared.ISOTime(row["started_at"]), "ended_at": shared.ISOTime(row["ended_at"]),
			"round_count": row["round_count"].Int(), "message_count": row["message_count"].Int(),
			"preview": row["preview"].String(), "latest_turn_id": row["latest_turn_id"].String(),
			"idle":                   now.Sub(row["ended_at"].Time()) >= 2*time.Hour,
			"previous_round_count":   row["previous_round_count"].Int(),
			"previous_message_count": row["previous_message_count"].Int(),
			"previous_ended_at":      shared.ISOTime(row["previous_ended_at"]),
			"previous_preview":       row["previous_preview"].String(),
		})
	}
	cursor := ""
	if more && len(list) > 0 {
		cursor = g.NewVar(list[len(list)-1]["segment_id"]).String()
	}
	current := []g.Map{}
	sessionID := shared.StringField(req, "current_session_id")
	if sessionID != "" {
		turnRows, queryErr := mojingdb.DB().GetAll(ctx, hardwareSegmentsCTE+`
            select * from labelled where session_id = $2 and turn_id = (
                select turn_id from labelled where session_id = $2
                order by created_at desc, event_kind desc, internal_seq desc, message_id desc limit 1
            ) order by created_at, event_kind, internal_seq, message_id
        `, userID, sessionID)
		if queryErr != nil {
			return nil, queryErr
		}
		for _, row := range turnRows {
			current = append(current, hardwareSegmentMessage(row.Map()))
		}
	}
	return g.Map{"segments": list, "has_more": more, "next_cursor": cursor,
		"server_now": now.Format(time.RFC3339Nano), "current_turn": current}, nil
}

// Segment membership is recomputed from the same owner-scoped event stream.
// The cursor is a real event ID inside that segment, so other segments can never
// enter the result, even if a caller supplies an unrelated cursor or turn ID.
func (s *sMojingChat) HardwareSegmentMessages(ctx context.Context, sessionID, segmentID string, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	return s.hardwareSegmentMessagesForUser(ctx, auth.UserID, sessionID, segmentID, req)
}

func (s *sMojingChat) hardwareSegmentMessagesForUser(ctx context.Context, userID, sessionID, segmentID string, req g.Map) (g.Map, error) {
	size := hardwareHistoryPageSize(shared.IntField(req, "page_size"))
	after := shared.StringField(req, "after")
	exclude := shared.StringField(req, "exclude_turn_id")
	found, err := mojingdb.DB().GetValue(ctx, hardwareSegmentsCTE+`
        select exists(select 1 from segments where segment_id = $2 and session_id = $3)
    `, userID, segmentID, sessionID)
	if err != nil {
		return nil, err
	}
	if !found.Bool() {
		return nil, shared.Fail(gcode.CodeNotFound, "HARDWARE_SEGMENT_NOT_FOUND")
	}
	rows, err := mojingdb.DB().GetAll(ctx, hardwareSegmentsCTE+`
        select * from labelled
        where segment_id = $2 and exists (select 1 from segments where segment_id = $2 and session_id = $3)
          and ($5 = '' or turn_id <> $5)
          and ($4 = '' or (created_at, event_kind, internal_seq, message_id) > (
              select created_at, event_kind, internal_seq, message_id from labelled
              where segment_id = $2 and message_id = $4
          ))
        order by created_at, event_kind, internal_seq, message_id limit $6
    `, userID, segmentID, sessionID, after, exclude, size+1)
	if err != nil {
		return nil, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	messages := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, hardwareSegmentMessage(row.Map()))
	}
	cursor := ""
	if more && len(messages) > 0 {
		cursor = g.NewVar(messages[len(messages)-1]["message_id"]).String()
	}
	return g.Map{"messages": messages, "has_more": more, "next_cursor": cursor}, nil
}

func hardwareSegmentMessage(row g.Map) g.Map {
	return g.Map{
		"message_id": g.NewVar(row["message_id"]).String(), "session_id": g.NewVar(row["session_id"]).String(),
		"segment_id": g.NewVar(row["segment_id"]).String(), "turn_id": g.NewVar(row["turn_id"]).String(),
		"sender_type": g.NewVar(row["sender_type"]).String(), "message_type": g.NewVar(row["message_type"]).String(),
		"content":   strings.TrimSpace(g.NewVar(row["content"]).String()),
		"image_url": g.NewVar(row["image_url"]).String(), "created_at": shared.ISOTime(row["created_at"]),
	}
}
