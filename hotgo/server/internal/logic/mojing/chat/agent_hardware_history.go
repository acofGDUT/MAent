package chat

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

// hardwareHistoryVisibleSessionsSQL is a subquery that lists Agent hardware
// session_ids the authenticated user may open. $1 is user_id. Active bindings
// keep a freshly paired empty device visible; owned events keep history after
// unbind. Message rows are still filtered by owner_user_id in the outer query.
const hardwareHistoryVisibleSessionsSQL = `
		select 'main:' || b.device_id::text as session_id
		from backend.user_device_bindings b
		where b.user_id::text = $1
		  and b.status = 'active'
		  and b.deleted = false
		union
		select m.session_id
		from agent.agent_messages m
		where m.owner_user_id::text = $1
		  and m.deleted = false
		  and m.role in ('user', 'assistant')
		  and coalesce(m.visible_to_user, true) = true
		  and m.session_id like 'main:%'
		union
		select a.session_id
		from agent.agent_media_assets a
		where a.owner_user_id::text = $1
		  and a.deleted = false
		  and a.media_type = 'image'
		  and nullif(a.media_url, '') is not null
		  and a.session_id like 'main:%'
	`

// listAgentHardwareSessions exposes hardware conversations directly from the
// Agent schema. A session is visible when the user currently binds the device
// (main:<device UUID>) or already owns events there. Events themselves are
// always filtered by the immutable owner_user_id captured when the turn
// entered Agent, so history follows the phone account after unbind and does
// not leak across later owners of the same device.
func (s *sMojingChat) listAgentHardwareSessions(
	ctx context.Context,
	userID string,
	pageNo int,
	pageSize int,
	offset int,
) (g.Map, error) {
	total, err := mojingdb.DB().GetValue(ctx, `
		select count(1)
		from (`+hardwareHistoryVisibleSessionsSQL+`) v
		join agent.agent_sessions s
		  on s.session_id = v.session_id
		 and s.deleted = false
	`, userID)
	if err != nil {
		return nil, err
	}

	rows, err := mojingdb.DB().GetAll(ctx, `
		select s.session_id,
		       substr(s.session_id, 6) as device_id,
		       coalesce(nullif(d.display_name, ''), nullif(d.device_code, ''), '魔镜精灵') as title,
		       s.created_at,
		       coalesce(last_event.created_at, s.updated_at, s.created_at) as updated_at,
		       coalesce(last_event.message_type, '') as last_message_type,
		       coalesce(last_event.content, '') as last_message_content,
		       last_event.created_at as last_message_send_time
		from (`+hardwareHistoryVisibleSessionsSQL+`) v
		join agent.agent_sessions s
		  on s.session_id = v.session_id
		 and s.deleted = false
		left join backend.devices d
		  on d.id::text = substr(s.session_id, 6)
		 and d.deleted = false
		left join lateral (
		  select event.message_type, event.content, event.created_at
		  from (
		    select m.message_type,
		           coalesce(m.text_content, '') as content,
		           m.created_at
		    from agent.agent_messages m
		    where m.session_id = s.session_id
		      and m.owner_user_id::text = $1
		      and m.role in ('user', 'assistant')
		      and coalesce(m.visible_to_user, true) = true
		      and m.deleted = false
		    union all
		    select 'image' as message_type, '[图片]' as content, a.created_at
		    from agent.agent_media_assets a
		    where a.session_id = s.session_id
		      and a.owner_user_id::text = $1
		      and a.media_type = 'image'
		      and nullif(a.media_url, '') is not null
		      and a.deleted = false
		  ) event
		  order by event.created_at desc
		  limit 1
		) last_event on true
		order by coalesce(last_event.created_at, s.updated_at, s.created_at) desc
		limit $2 offset $3
	`, userID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	list := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		item := g.Map{
			"session_id":   row["session_id"].String(),
			"sessionId":    row["session_id"].String(),
			"title":        row["title"].String(),
			"session_type": "hardware_dialogue",
			"type":         1,
			"status":       0,
			"device_id":    row["device_id"].String(),
			"deviceId":     row["device_id"].String(),
			"created_at":   shared.ISOTime(row["created_at"]),
			"createTime":   shared.ISOTime(row["created_at"]),
			"updated_at":   shared.ISOTime(row["updated_at"]),
			"updateTime":   shared.ISOTime(row["updated_at"]),
		}
		if !row["last_message_send_time"].IsNil() {
			item["lastMessage"] = g.Map{
				"content":     row["last_message_content"].String(),
				"messageType": row["last_message_type"].String(),
				"sendTime":    shared.ISOTime(row["last_message_send_time"]),
			}
			item["last_message"] = item["lastMessage"]
		}
		list = append(list, item)
	}
	return g.Map{"list": list, "total": total.Int(), "pageNo": pageNo, "pageSize": pageSize}, nil
}

// agentHardwareMessages returns a stable, chronological event stream built
// from Agent text messages and hardware image assets. It reports found=false
// when the requested session is not an Agent hardware session owned by userID,
// allowing the caller to fall back to the normal backend chat tables.
func (s *sMojingChat) agentHardwareMessages(
	ctx context.Context,
	userID string,
	sessionID string,
	afterSeq int64,
	limit int,
) ([]g.Map, bool, error) {
	owned, err := mojingdb.DB().GetValue(ctx, `
		select exists(
		  select 1
		  from agent.agent_sessions s
		  where s.session_id = $2
		    and s.deleted = false
		    and exists (
		      select 1
		      from (`+hardwareHistoryVisibleSessionsSQL+`) v
		      where v.session_id = s.session_id
		    )
		)
	`, userID, sessionID)
	if err != nil {
		return nil, false, err
	}
	if !owned.Bool() {
		return nil, false, nil
	}

	limitClause := ""
	if limit > 0 {
		limitClause = fmt.Sprintf(" limit %d", limit)
	}
	rows, err := mojingdb.DB().GetAll(ctx, `
		with events as (
		  select 'agent-message:' || m.message_id as message_id,
		         m.role as sender_type,
		         case when m.message_type = 'user_message' then 'text'
		              when m.message_type = 'assistant_reply' then 'text'
		              else m.message_type end as message_type,
		         coalesce(m.text_content, '') as content,
		         '' as image_url,
		         m.created_at,
		         0 as event_kind,
		         m.seq as internal_seq
		  from agent.agent_messages m
		  where m.session_id = $1
		    and m.owner_user_id::text = $3
		    and m.role in ('user', 'assistant')
		    -- Agent may persist lifecycle/tool events with no user-visible text.
		    -- They are not dialogue bubbles and must not become blank replies.
		    and nullif(btrim(coalesce(m.text_content, '')), '') is not null
		    and coalesce(m.visible_to_user, true) = true
		    and m.deleted = false
		  union all
		  select 'agent-media:' || a.media_id as message_id,
		         'user' as sender_type,
		         'image' as message_type,
		         '' as content,
		         a.media_url as image_url,
		         a.created_at,
		         1 as event_kind,
		         0::bigint as internal_seq
		  from agent.agent_media_assets a
		  where a.session_id = $1
		    and a.owner_user_id::text = $3
		    and a.media_type = 'image'
		    and nullif(a.media_url, '') is not null
		    and a.deleted = false
		), numbered as (
		  select events.*,
		         row_number() over (
		           order by created_at, event_kind, internal_seq, message_id
		         ) as message_seq
		  from events
		)
		select message_id, sender_type, message_type, content, image_url,
		       created_at, message_seq
		from numbered
		where message_seq > $2
		order by message_seq desc`+limitClause, sessionID, afterSeq, userID)
	if err != nil {
		return nil, true, err
	}

	messages := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, g.Map{
			"message_id":   row["message_id"].String(),
			"session_id":   sessionID,
			"message_seq":  row["message_seq"].Int64(),
			"user_id":      userID,
			"sender_type":  row["sender_type"].String(),
			"message_type": row["message_type"].String(),
			"content":      row["content"].String(),
			"image_url":    row["image_url"].String(),
			"created_at":   shared.ISOTime(row["created_at"]),
		})
	}
	// rows 按 message_seq 倒序返回；保持 chatMessages 契约为正序（供增量同步使用）
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, true, nil
}
