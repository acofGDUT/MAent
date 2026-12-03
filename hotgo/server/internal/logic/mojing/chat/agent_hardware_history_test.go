package chat

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

func TestAgentHardwareHistoryIsolatedByImmutableOwner(t *testing.T) {
	ctx := context.Background()
	configureChatProjectionTestDB(t, ctx)

	oldUserID, _ := createChatProjectionTestUser(t, ctx)
	newUserID, _ := createChatProjectionTestUser(t, ctx)
	deviceID := uuid.NewString()
	sessionID := "main:" + deviceID
	oldBindingID := uuid.NewString()
	newBindingID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from agent.agent_media_assets where session_id=$1`, sessionID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from agent.agent_messages where session_id=$1`, sessionID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from agent.agent_sessions where session_id=$1`, sessionID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.user_device_bindings where device_id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.devices where id=$1`, deviceID)
	})

	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', 'activated')
	`, deviceID, "owner-isolation-"+deviceID[:8])
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.user_device_bindings
		  (id,user_id,device_id,is_primary,status,bind_source,bound_at,unbound_at)
		values
		  ($1,$2,$3,false,'unbound','test',now()-interval '2 hours',now()-interval '1 hour'),
		  ($4,$5,$3,true,'active','test',now()-interval '30 minutes',null)
	`, oldBindingID, oldUserID, deviceID, newBindingID, newUserID)
	if err != nil {
		t.Fatalf("insert bindings: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into agent.agent_sessions
		  (session_id,user_id,tenant_key,session_type,is_primary,last_consolidated_seq,created_at,updated_at,deleted)
		values ($1,$2,$2,'main',true,0,now(),now(),false)
	`, sessionID, oldUserID)
	if err != nil {
		t.Fatalf("insert session: %v", err)
	}

	_, err = mojingdb.DB().Exec(ctx, `
		insert into agent.agent_messages
		  (message_id,user_id,tenant_key,session_id,seq,role,message_type,source_type,text_content,
		   content_json,message_json,tokens_estimate,visible_to_user,owner_user_id,binding_id,created_at,updated_at,deleted)
		values
		  ($1,$2,$2,$3,1,'assistant','assistant_reply','assistant','old private reply',
		   '{"role":"assistant","content":"old private reply"}'::jsonb,'{"role":"assistant","content":"old private reply"}'::jsonb,
		   4,true,$2,$4,now()-interval '90 minutes',now(),false),
		  ($5,$6,$6,$3,2,'assistant','assistant_reply','assistant','new private reply',
		   '{"role":"assistant","content":"new private reply"}'::jsonb,'{"role":"assistant","content":"new private reply"}'::jsonb,
		   4,true,$6,$7,now(),now(),false)
	`, "old-"+uuid.NewString(), oldUserID, sessionID, oldBindingID,
		"new-"+uuid.NewString(), newUserID, newBindingID)
	if err != nil {
		t.Fatalf("insert messages: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into agent.agent_media_assets
		  (media_id,user_id,tenant_key,session_id,message_id,media_type,media_kind,media_url,
		   latest_analysis_status,metadata_json,owner_user_id,binding_id,created_at,updated_at,deleted)
		values
		  ($1,$2,$2,$3,$1,'image','unknown','https://example.test/old.jpg','uploaded','{}'::jsonb,$2,$4,now()-interval '90 minutes',now(),false),
		  ($5,$6,$6,$3,$5,'image','unknown','https://example.test/new.jpg','uploaded','{}'::jsonb,$6,$7,now(),now(),false)
	`, "old-media-"+uuid.NewString(), oldUserID, sessionID, oldBindingID,
		"new-media-"+uuid.NewString(), newUserID, newBindingID)
	if err != nil {
		t.Fatalf("insert media: %v", err)
	}

	service := New().(*sMojingChat)
	newMessages, found, err := service.agentHardwareMessages(ctx, newUserID, sessionID, 0, 100)
	if err != nil || !found || len(newMessages) != 2 {
		t.Fatalf("new owner found=%v messages=%#v err=%v", found, newMessages, err)
	}
	for _, message := range newMessages {
		if g.NewVar(message["content"]).String() == "old private reply" || g.NewVar(message["image_url"]).String() == "https://example.test/old.jpg" {
			t.Fatalf("old owner data leaked: %#v", message)
		}
	}

	oldMessages, oldFound, err := service.agentHardwareMessages(ctx, oldUserID, sessionID, 0, 100)
	if err != nil || oldFound || len(oldMessages) != 0 {
		t.Fatalf("unbound old owner found=%v messages=%#v err=%v", oldFound, oldMessages, err)
	}

	_, err = mojingdb.DB().Exec(ctx, `
		update backend.user_device_bindings set status='unbound',unbound_at=now() where id=$1;
		insert into backend.user_device_bindings
		  (id,user_id,device_id,is_primary,status,bind_source,bound_at,unbound_at)
		values ($2,$3,$4,true,'active','test',now(),null)
	`, newBindingID, uuid.NewString(), oldUserID, deviceID)
	if err != nil {
		t.Fatalf("rebind old owner: %v", err)
	}
	oldMessages, oldFound, err = service.agentHardwareMessages(ctx, oldUserID, sessionID, 0, 100)
	if err != nil || !oldFound || len(oldMessages) != 2 {
		t.Fatalf("rebound old owner found=%v messages=%#v err=%v", oldFound, oldMessages, err)
	}
	for _, message := range oldMessages {
		if g.NewVar(message["content"]).String() == "new private reply" || g.NewVar(message["image_url"]).String() == "https://example.test/new.jpg" {
			t.Fatalf("new owner data leaked to rebound old owner: %#v", message)
		}
	}
}
