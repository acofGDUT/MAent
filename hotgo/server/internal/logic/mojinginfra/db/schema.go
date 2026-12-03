package db

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
)

func appBehaviorSchemaStatements() []string {
	return []string{
		`create schema if not exists dashboard`,
		`create table if not exists dashboard.app_behavior_events (
			id uuid primary key,
			schema_version smallint not null,
			event_id text not null,
			user_id uuid not null,
			mini_session_id text not null,
			page_view_id text,
			page_id text not null,
			event_type text not null,
			trigger_id text not null,
			source_page_id text,
			occurred_at bigint not null,
			device_id text,
			value jsonb,
			app_version text not null,
			trace_id text,
			received_at timestamptz not null default now(),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false,
			constraint app_behavior_events_schema_version_check check (schema_version = 1),
			constraint app_behavior_events_event_type_check check (event_type in ('enter','leave','action'))
		)`,
		`alter table dashboard.app_behavior_events add column if not exists id uuid`,
		`alter table dashboard.app_behavior_events add column if not exists schema_version smallint`,
		`alter table dashboard.app_behavior_events add column if not exists event_id text`,
		`alter table dashboard.app_behavior_events add column if not exists user_id uuid`,
		`alter table dashboard.app_behavior_events add column if not exists mini_session_id text`,
		`alter table dashboard.app_behavior_events add column if not exists page_view_id text`,
		`alter table dashboard.app_behavior_events add column if not exists page_id text`,
		`alter table dashboard.app_behavior_events add column if not exists event_type text`,
		`alter table dashboard.app_behavior_events add column if not exists trigger_id text`,
		`alter table dashboard.app_behavior_events add column if not exists source_page_id text`,
		`alter table dashboard.app_behavior_events add column if not exists occurred_at bigint`,
		`alter table dashboard.app_behavior_events add column if not exists device_id text`,
		`alter table dashboard.app_behavior_events add column if not exists value jsonb`,
		`alter table dashboard.app_behavior_events add column if not exists app_version text`,
		`alter table dashboard.app_behavior_events add column if not exists trace_id text`,
		`alter table dashboard.app_behavior_events add column if not exists received_at timestamptz`,
		`alter table dashboard.app_behavior_events add column if not exists created_at timestamptz`,
		`alter table dashboard.app_behavior_events add column if not exists updated_at timestamptz`,
		`alter table dashboard.app_behavior_events add column if not exists deleted boolean`,
		`update dashboard.app_behavior_events
		set received_at = coalesce(received_at, created_at, updated_at, now()),
			created_at = coalesce(created_at, received_at, updated_at, now()),
			updated_at = coalesce(updated_at, received_at, created_at, now()),
			deleted = coalesce(deleted, false)`,
		`update dashboard.app_behavior_events
		set deleted = true
		where id is null or schema_version is null or nullif(btrim(event_id), '') is null
			or user_id is null or nullif(btrim(mini_session_id), '') is null
			or nullif(btrim(page_id), '') is null or nullif(btrim(event_type), '') is null
			or nullif(btrim(trigger_id), '') is null or occurred_at is null
			or nullif(btrim(app_version), '') is null`,
		`update dashboard.app_behavior_events
		set id = coalesce(id, gen_random_uuid()),
			schema_version = 1,
			event_id = coalesce(nullif(btrim(event_id), ''), 'legacy_' || gen_random_uuid()::text),
			user_id = coalesce(user_id, '00000000-0000-0000-0000-000000000000'::uuid),
			mini_session_id = coalesce(nullif(btrim(mini_session_id), ''), 'legacy_' || gen_random_uuid()::text),
			page_id = coalesce(nullif(btrim(page_id), ''), 'page.legacy_unknown'),
			event_type = case when event_type in ('enter','leave','action') then event_type else 'action' end,
			trigger_id = coalesce(nullif(btrim(trigger_id), ''), 'legacy.migrated'),
			occurred_at = coalesce(occurred_at, (extract(epoch from coalesce(received_at, created_at, now())) * 1000)::bigint),
			app_version = coalesce(nullif(btrim(app_version), ''), 'legacy')`,
		`alter table dashboard.app_behavior_events alter column schema_version set default 1`,
		`alter table dashboard.app_behavior_events alter column received_at set default now()`,
		`alter table dashboard.app_behavior_events alter column created_at set default now()`,
		`alter table dashboard.app_behavior_events alter column updated_at set default now()`,
		`alter table dashboard.app_behavior_events alter column deleted set default false`,
		`alter table dashboard.app_behavior_events
			alter column id set not null,
			alter column schema_version set not null,
			alter column event_id set not null,
			alter column user_id set not null,
			alter column mini_session_id set not null,
			alter column page_id set not null,
			alter column event_type set not null,
			alter column trigger_id set not null,
			alter column occurred_at set not null,
			alter column app_version set not null,
			alter column received_at set not null,
			alter column created_at set not null,
			alter column updated_at set not null,
			alter column deleted set not null`,
		`with duplicate_ids as (
			select ctid, row_number() over (partition by id order by received_at, ctid) as duplicate_number
			from dashboard.app_behavior_events
		)
		update dashboard.app_behavior_events event
		set id = gen_random_uuid(), deleted = true
		from duplicate_ids duplicate
		where event.ctid = duplicate.ctid and duplicate.duplicate_number > 1`,
		`do $migration$
		declare existing_primary_key text;
		begin
			select conname into existing_primary_key
			from pg_constraint
			where conrelid = 'dashboard.app_behavior_events'::regclass and contype = 'p'
			limit 1;

			if existing_primary_key is not null and not exists (
				select 1 from pg_constraint
				where conrelid = 'dashboard.app_behavior_events'::regclass
					and contype = 'p' and pg_get_constraintdef(oid) = 'PRIMARY KEY (id)'
			) then
				execute format('alter table dashboard.app_behavior_events drop constraint %I', existing_primary_key);
			end if;

			if not exists (
				select 1 from pg_constraint
				where conrelid = 'dashboard.app_behavior_events'::regclass
					and contype = 'p' and pg_get_constraintdef(oid) = 'PRIMARY KEY (id)'
			) then
				alter table dashboard.app_behavior_events
					add constraint app_behavior_events_pkey primary key (id);
			end if;
		end;
		$migration$`,
		`alter table dashboard.app_behavior_events drop constraint if exists app_behavior_events_schema_version_check`,
		`alter table dashboard.app_behavior_events add constraint app_behavior_events_schema_version_check check (schema_version = 1)`,
		`alter table dashboard.app_behavior_events drop constraint if exists app_behavior_events_event_type_check`,
		`alter table dashboard.app_behavior_events add constraint app_behavior_events_event_type_check check (event_type in ('enter','leave','action'))`,
		`with duplicate_event_ids as (
			select ctid, row_number() over (partition by event_id order by received_at, ctid) as duplicate_number
			from dashboard.app_behavior_events
		)
		update dashboard.app_behavior_events event
		set event_id = left(event.event_id, 80) || '_legacy_' || event.id::text,
			deleted = true
		from duplicate_event_ids duplicate
		where event.ctid = duplicate.ctid and duplicate.duplicate_number > 1`,
		`drop index if exists dashboard.uq_app_behavior_events_event_id`,
		`create unique index uq_app_behavior_events_event_id on dashboard.app_behavior_events (event_id)`,
		`drop index if exists dashboard.idx_app_behavior_events_user_time`,
		`create index idx_app_behavior_events_user_time on dashboard.app_behavior_events (user_id, occurred_at) where deleted = false`,
		`drop index if exists dashboard.idx_app_behavior_events_session_time`,
		`create index idx_app_behavior_events_session_time on dashboard.app_behavior_events (mini_session_id, occurred_at) where deleted = false`,
		`drop index if exists dashboard.idx_app_behavior_events_page_time`,
		`create index idx_app_behavior_events_page_time on dashboard.app_behavior_events (page_id, occurred_at) where deleted = false`,
		`drop index if exists dashboard.idx_app_behavior_events_page_view_time`,
		`create index idx_app_behavior_events_page_view_time on dashboard.app_behavior_events (page_view_id, occurred_at) where deleted = false and page_view_id is not null`,
		`drop index if exists dashboard.idx_app_behavior_events_trigger_time`,
		`create index idx_app_behavior_events_trigger_time on dashboard.app_behavior_events (trigger_id, occurred_at) where deleted = false`,
		`drop index if exists dashboard.idx_app_behavior_events_received_at`,
		`create index idx_app_behavior_events_received_at on dashboard.app_behavior_events (received_at) where deleted = false`,
	}
}

func EnsureSchema(ctx context.Context) error {
	ready, err := schemaReady(ctx)
	if err != nil {
		return err
	}
	if ready {
		return nil
	}
	statements := append(appBehaviorSchemaStatements(), []string{
		`alter table agent.agent_messages add column if not exists owner_user_id uuid`,
		`alter table agent.agent_messages add column if not exists binding_id uuid`,
		`alter table agent.agent_media_assets add column if not exists owner_user_id uuid`,
		`alter table agent.agent_media_assets add column if not exists binding_id uuid`,
		`create index if not exists idx_agent_messages_owner_session_time on agent.agent_messages (owner_user_id, session_id, created_at) where deleted=false and owner_user_id is not null`,
		`create index if not exists idx_agent_messages_binding_time on agent.agent_messages (binding_id, created_at) where deleted=false and binding_id is not null`,
		`create index if not exists idx_agent_media_owner_session_time on agent.agent_media_assets (owner_user_id, session_id, created_at) where deleted=false and owner_user_id is not null`,
		`create index if not exists idx_agent_media_binding_time on agent.agent_media_assets (binding_id, created_at) where deleted=false and binding_id is not null`,
		`with matched as (
		  select m.message_id,
		         (select b.user_id from backend.user_device_bindings b
		          where b.device_id::text=substring(m.session_id from 6)
		            and m.created_at>=b.bound_at and (b.unbound_at is null or m.created_at<b.unbound_at)
		            and b.deleted=false order by b.bound_at desc, b.created_at desc limit 1) as owner_user_id,
		         (select b.id from backend.user_device_bindings b
		          where b.device_id::text=substring(m.session_id from 6)
		            and m.created_at>=b.bound_at and (b.unbound_at is null or m.created_at<b.unbound_at)
		            and b.deleted=false order by b.bound_at desc, b.created_at desc limit 1) as binding_id
		  from agent.agent_messages m
		  where m.owner_user_id is null and m.binding_id is null and m.session_id like 'main:%'
		)
		update agent.agent_messages m set owner_user_id=matched.owner_user_id, binding_id=matched.binding_id
		from matched where m.message_id=matched.message_id and matched.owner_user_id is not null and matched.binding_id is not null`,
		`with matched as (
		  select a.media_id,
		         (select b.user_id from backend.user_device_bindings b
		          where b.device_id::text=substring(a.session_id from 6)
		            and a.created_at>=b.bound_at and (b.unbound_at is null or a.created_at<b.unbound_at)
		            and b.deleted=false order by b.bound_at desc, b.created_at desc limit 1) as owner_user_id,
		         (select b.id from backend.user_device_bindings b
		          where b.device_id::text=substring(a.session_id from 6)
		            and a.created_at>=b.bound_at and (b.unbound_at is null or a.created_at<b.unbound_at)
		            and b.deleted=false order by b.bound_at desc, b.created_at desc limit 1) as binding_id
		  from agent.agent_media_assets a
		  where a.owner_user_id is null and a.binding_id is null and a.session_id like 'main:%'
		)
		update agent.agent_media_assets a set owner_user_id=matched.owner_user_id, binding_id=matched.binding_id
		from matched where a.media_id=matched.media_id and matched.owner_user_id is not null and matched.binding_id is not null`,
		`alter table backend.chat_messages add column if not exists source_type text`,
		`alter table backend.chat_messages add column if not exists source_id text`,
		`alter table backend.chat_messages add column if not exists idempotency_key text`,
		`alter table backend.chat_messages add column if not exists card_json jsonb`,
		`create unique index if not exists uq_chat_messages_agent_idempotency on backend.chat_messages (user_id, idempotency_key) where deleted = false and idempotency_key is not null`,
		`alter table backend.backend_tasks add column if not exists external_task_id text`,
		`alter table backend.backend_tasks add column if not exists progress_percent integer`,
		`alter table backend.backend_tasks add column if not exists card_json jsonb`,
		`alter table backend.devices add column if not exists hardware_model text`,
		`update backend.devices set hardware_model = 'mojing_mirror_v1' where hardware_model is null or btrim(hardware_model) = ''`,
		`alter table backend.devices alter column hardware_model set default 'mojing_mirror_v1'`,
		`alter table backend.devices alter column hardware_model set not null`,
		`alter table backend.devices add column if not exists firmware_channel text`,
		`update backend.devices set firmware_channel = 'stable' where firmware_channel is null or btrim(firmware_channel) = ''`,
		`alter table backend.devices alter column firmware_channel set default 'stable'`,
		`alter table backend.devices alter column firmware_channel set not null`,
		`alter table backend.devices add column if not exists current_firmware_version_code integer`,
		`alter table backend.devices add column if not exists target_firmware_release_id uuid`,
		`alter table backend.devices add column if not exists target_firmware_version text`,
		`alter table backend.devices add column if not exists target_firmware_version_code integer`,
		`alter table backend.devices add column if not exists ota_status text not null default 'idle'`,
		`alter table backend.devices add column if not exists last_ota_command_id text`,
		`alter table backend.devices add column if not exists last_ota_result_at timestamptz`,
		`alter table backend.devices add column if not exists last_ota_error_code text`,
		`alter table backend.devices add column if not exists last_ota_error_message text`,
		`alter table backend.devices add column if not exists hardware_public_key text`,
		`alter table backend.devices add column if not exists device_sn text`,
		`update backend.devices d
		 set device_sn = upper(btrim(d.hardware_fingerprint_hint))
		 where d.device_sn is null and nullif(btrim(d.hardware_fingerprint_hint), '') is not null
		   and not exists (
		     select 1 from backend.devices other
		     where other.id <> d.id and other.deleted = false
		       and upper(btrim(other.hardware_fingerprint_hint)) = upper(btrim(d.hardware_fingerprint_hint))
		   )`,
		`create unique index if not exists uq_devices_device_sn on backend.devices (device_sn) where deleted = false and device_sn is not null`,
		`alter table backend.devices add column if not exists factory_batch_id text`,
		`alter table backend.devices add column if not exists factory_manufactured_at timestamptz`,
		`alter table backend.devices add column if not exists registration_secret_version text`,
		`alter table backend.devices add column if not exists registration_secret text`,
		`alter table backend.devices add column if not exists last_registration_error_code text`,
		`alter table backend.devices add column if not exists last_registration_error_message text`,
		`alter table backend.devices add column if not exists last_registration_trace_id text`,
		`alter table backend.devices add column if not exists hardware_cleanup_status text`,
		`update backend.devices set hardware_cleanup_status = 'idle' where hardware_cleanup_status is null or btrim(hardware_cleanup_status) = ''`,
		`alter table backend.devices alter column hardware_cleanup_status set default 'idle'`,
		`alter table backend.devices alter column hardware_cleanup_status set not null`,
		`alter table backend.devices drop constraint if exists devices_hardware_cleanup_status_check`,
		`alter table backend.devices add constraint devices_hardware_cleanup_status_check check (hardware_cleanup_status in ('idle','pending','completed'))`,
		`alter table backend.devices add column if not exists last_unbind_command_id text`,
		`alter table backend.devices drop constraint if exists devices_lifecycle_status_check`,
		`alter table backend.devices add constraint devices_lifecycle_status_check check (lifecycle_status in ('provisioning','registered','activated','disabled','retired'))`,
		`alter table backend.devices drop constraint if exists devices_ota_status_check`,
		`alter table backend.devices add constraint devices_ota_status_check check (ota_status in ('idle','pending','sent','downloading','ack_success','ack_failed','failed','completed','timeout'))`,
		`alter table backend.firmware_releases add column if not exists hardware_model text`,
		`update backend.firmware_releases set hardware_model = coalesce(nullif(btrim(hardware_model), ''), 'mojing_mirror_v1') where hardware_model is null or btrim(hardware_model) = ''`,
		`alter table backend.firmware_releases alter column hardware_model set default 'mojing_mirror_v1'`,
		`alter table backend.firmware_releases alter column hardware_model set not null`,
		`alter table backend.firmware_releases add column if not exists firmware_channel text`,
		`update backend.firmware_releases set firmware_channel = coalesce(nullif(btrim(firmware_channel), ''), 'stable') where firmware_channel is null or btrim(firmware_channel) = ''`,
		`alter table backend.firmware_releases alter column firmware_channel set default 'stable'`,
		`alter table backend.firmware_releases alter column firmware_channel set not null`,
		`alter table backend.firmware_releases add column if not exists artifact_media_asset_id uuid`,
		`alter table backend.firmware_releases add column if not exists checksum_md5 text`,
		`alter table backend.firmware_releases add column if not exists is_latest boolean not null default false`,
		`alter table backend.firmware_releases add column if not exists release_notes text`,
		`drop index if exists backend.uq_firmware_releases_version_code`,
		`drop index if exists backend.uq_firmware_releases_version_name`,
		`drop index if exists backend.idx_firmware_releases_latest`,
		`create unique index if not exists uq_firmware_releases_hw_channel_version_code on backend.firmware_releases (hardware_model, firmware_channel, version_code) where deleted = false`,
		`create unique index if not exists uq_firmware_releases_hw_channel_version_name on backend.firmware_releases (hardware_model, firmware_channel, version_name) where deleted = false`,
		`create unique index if not exists uq_firmware_releases_hw_channel_latest on backend.firmware_releases (hardware_model, firmware_channel) where deleted = false and release_status = 'released' and is_latest = true`,
		`create index if not exists idx_firmware_releases_hw_channel_latest_select on backend.firmware_releases (hardware_model, firmware_channel, release_status, is_latest, version_code desc) where deleted = false`,
		`alter table backend.device_licenses add column if not exists credential_media_asset_id uuid`,
		`alter table backend.device_licenses add column if not exists trace_id text`,
		`alter table backend.device_licenses add column if not exists retry_count integer not null default 0`,
		`alter table backend.device_licenses add column if not exists last_retry_at timestamptz`,
		`alter table backend.device_licenses add column if not exists provider_payload jsonb not null default '{}'::jsonb`,
		`alter table backend.device_licenses drop constraint if exists chk_device_licenses_provider_payload_object`,
		`alter table backend.device_licenses add constraint chk_device_licenses_provider_payload_object check (jsonb_typeof(provider_payload) = 'object')`,
		`create table if not exists backend.admin_operation_audits (
			id uuid primary key,
			actor_admin_id text,
			action text not null,
			target_type text not null,
			target_id text not null,
			reason text not null,
			before_summary jsonb not null default '{}'::jsonb,
			after_summary jsonb not null default '{}'::jsonb,
			trace_id text,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create index if not exists idx_admin_operation_audits_target on backend.admin_operation_audits (target_type, target_id, created_at desc) where deleted = false`,
		`create index if not exists idx_admin_operation_audits_trace on backend.admin_operation_audits (trace_id) where deleted = false and trace_id is not null`,
		`create table if not exists backend.device_mqtt_inbound_events (
			id uuid primary key,
			mqtt_device_key text,
			device_id uuid,
			topic text not null,
			message_type text not null,
			processing_status text not null,
			error_code text,
			error_message text,
			payload jsonb not null default '{}'::jsonb,
			result_summary jsonb not null default '{}'::jsonb,
			trace_id text,
			received_at timestamptz not null default now(),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create index if not exists idx_device_mqtt_inbound_events_device on backend.device_mqtt_inbound_events (device_id, received_at desc) where deleted = false and device_id is not null`,
		`create index if not exists idx_device_mqtt_inbound_events_key on backend.device_mqtt_inbound_events (mqtt_device_key, received_at desc) where deleted = false and mqtt_device_key is not null`,
		`create index if not exists idx_device_mqtt_inbound_events_status on backend.device_mqtt_inbound_events (processing_status, received_at desc) where deleted = false`,
		`alter table backend.device_mqtt_inbound_events add column if not exists command_id text`,
		`alter table backend.device_mqtt_inbound_events add column if not exists raw_payload_preview text`,
		`create index if not exists idx_device_mqtt_inbound_events_retention on backend.device_mqtt_inbound_events (received_at) where deleted = false`,
		`alter table backend.device_commands drop constraint if exists device_commands_status_check`,
		`alter table backend.device_commands add constraint device_commands_status_check check (status in ('created','accepted','published','sent','executing','publish_failed','ack_success','ack_failed','timeout'))`,
		`alter table backend.device_commands drop constraint if exists device_commands_source_check`,
		`alter table backend.device_commands add constraint device_commands_source_check check (source in ('miniapp','app','agent','internal','test','admin','system','vendor'))`,
		`drop index if exists backend.idx_device_commands_waiting_timeout`,
		`create index idx_device_commands_waiting_timeout on backend.device_commands (timeout_at) where deleted = false and timeout_at is not null and status in ('created','accepted','published','sent','executing')`,
		`create index if not exists idx_device_state_current_stale_online on backend.device_state_current (last_message_at) where deleted = false and online_state = 'online'`,
		`create table if not exists backend.device_rtc_rooms (
			id uuid primary key,
			device_id uuid not null,
			user_id uuid,
			room_id text not null,
			task_id text not null,
			rtc_user_id text not null,
			bot_user_id text not null,
			rtc_token_hash text,
			token_expires_at timestamptz,
			auto_leave_at timestamptz,
			room_status text not null default 'active',
			start_status text not null default 'pending',
			start_request jsonb not null default '{}'::jsonb,
			start_response jsonb not null default '{}'::jsonb,
			last_error_code text,
			last_error_message text,
			trace_id text,
			ended_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`alter table backend.device_rtc_rooms add column if not exists auto_leave_at timestamptz`,
		`alter table backend.device_rtc_rooms drop constraint if exists device_rtc_rooms_room_status_check`,
		`alter table backend.device_rtc_rooms add constraint device_rtc_rooms_room_status_check check (room_status in ('active','closing','replaced','closed','failed'))`,
		`alter table backend.device_rtc_rooms drop constraint if exists device_rtc_rooms_start_status_check`,
		`alter table backend.device_rtc_rooms add constraint device_rtc_rooms_start_status_check check (start_status in ('pending','started','failed'))`,
		`create index if not exists idx_device_rtc_rooms_device_active on backend.device_rtc_rooms (device_id, created_at desc) where deleted = false and room_status = 'active'`,
		`create index if not exists idx_device_rtc_rooms_auto_leave on backend.device_rtc_rooms (auto_leave_at) where deleted = false and room_status = 'active' and auto_leave_at is not null`,
		`create index if not exists idx_device_rtc_rooms_room on backend.device_rtc_rooms (room_id, created_at desc) where deleted = false`,
		`create index if not exists idx_device_rtc_rooms_trace on backend.device_rtc_rooms (trace_id) where deleted = false and trace_id is not null`,
		`create table if not exists backend.device_rtc_callback_events (
			id uuid primary key,
			rtc_room_id uuid not null,
			device_id uuid not null,
			user_id uuid,
			room_id text not null,
			task_id text not null,
			event_kind text not null,
			event_name text,
			external_event_id text,
			external_event_time bigint,
			round_id bigint,
			signature_valid boolean not null default false,
			payload_sha256 text not null,
			payload jsonb not null default '{}'::jsonb,
			trace_id text,
			received_at timestamptz not null default now(),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`alter table backend.device_rtc_callback_events drop constraint if exists device_rtc_callback_events_kind_check`,
		`alter table backend.device_rtc_callback_events add constraint device_rtc_callback_events_kind_check check (event_kind in ('status','subtitle','function_call'))`,
		`create unique index if not exists uq_device_rtc_callback_events_payload on backend.device_rtc_callback_events (room_id, event_kind, payload_sha256) where deleted = false`,
		`create index if not exists idx_device_rtc_callback_events_room on backend.device_rtc_callback_events (room_id, received_at desc) where deleted = false`,
		`create index if not exists idx_device_rtc_callback_events_device on backend.device_rtc_callback_events (device_id, received_at desc) where deleted = false`,
		`create index if not exists idx_device_rtc_callback_events_trace on backend.device_rtc_callback_events (trace_id) where deleted = false and trace_id is not null`,
		`create table if not exists backend.device_tokens (
				id uuid primary key,
				device_id uuid not null,
			token_hash text not null,
			token_scope text not null default 'hardware_api',
			expires_at timestamptz,
			revoked_at timestamptz,
			last_used_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false
			)`,
		`alter table backend.device_tokens alter column expires_at drop not null`,
		`update backend.device_tokens
		 set expires_at=null, updated_at=now()
		 where revoked_at is null and deleted=false and expires_at is not null`,
		`create unique index if not exists uq_device_tokens_hash_active on backend.device_tokens (token_hash) where deleted = false and revoked_at is null`,
		`create index if not exists idx_device_tokens_device_scope on backend.device_tokens (device_id, token_scope, expires_at desc) where deleted = false`,
		`alter table backend.device_tokens add column if not exists proof_nonce_hash text`,
		`create unique index if not exists uq_device_tokens_proof_nonce on backend.device_tokens (device_id, proof_nonce_hash) where deleted=false and proof_nonce_hash is not null`,
		`create table if not exists backend.device_pairing_sessions (
				id uuid primary key,
				user_id uuid not null,
				device_id uuid,
				device_hint text,
				pairing_token_hash text not null,
				status text not null default 'pending',
				started_at timestamptz not null default now(),
				expires_at timestamptz not null,
				wifi_sent_at timestamptz,
				device_registered_at timestamptz,
				mqtt_online_at timestamptz,
				activated_at timestamptz,
				bound_at timestamptz,
				completed_at timestamptz,
				cancelled_at timestamptz,
				failed_at timestamptz,
				last_error_code text,
				last_error_message text,
				trace_id text,
				created_at timestamptz not null default now(),
				updated_at timestamptz not null default now(),
				deleted boolean not null default false
			)`,
		`alter table backend.device_pairing_sessions add column if not exists operation_type text not null default 'initial' check (operation_type in ('initial','reconfigure'))`,
		`alter table backend.device_pairing_sessions drop constraint if exists device_pairing_sessions_status_check`,
		`alter table backend.device_pairing_sessions add constraint device_pairing_sessions_status_check check (status in ('pending','wifi_sent','device_registered','mqtt_online','activated','bound','success','timeout','cancelled','failed'))`,
		`create unique index if not exists uq_device_pairing_sessions_token_active on backend.device_pairing_sessions (pairing_token_hash) where deleted = false`,
		`create index if not exists idx_device_pairing_sessions_user_status on backend.device_pairing_sessions (user_id, status, created_at desc) where deleted = false`,
		`create index if not exists idx_device_pairing_sessions_device on backend.device_pairing_sessions (device_id, created_at desc) where deleted = false and device_id is not null`,
		`create table if not exists backend.vendor_test_tokens (
			id uuid primary key,
			name text not null,
			token_hash text not null,
			enabled boolean not null default true,
			last_used_at timestamptz,
			revoked_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create unique index if not exists uq_vendor_test_tokens_hash_active on backend.vendor_test_tokens (token_hash) where deleted = false`,
		`create index if not exists idx_vendor_test_tokens_enabled on backend.vendor_test_tokens (enabled, created_at desc) where deleted = false`,
		`create unique index if not exists uq_users_mobile_active on backend.users (mobile) where deleted = false and mobile is not null and btrim(mobile) <> ''`,
		`create unique index if not exists uq_auth_identities_phone_subject_active on backend.auth_identities (subject) where deleted = false and identity_type = 'phone'`,
		`create unique index if not exists uq_auth_identities_user_phone_active on backend.auth_identities (user_id) where deleted = false and identity_type = 'phone'`,
	}...)
	return DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`select pg_advisory_xact_lock(hashtext('hotgo_mojing_backend_schema'))`); err != nil {
			return err
		}
		ready, err := schemaReady(ctx)
		if err != nil {
			return err
		}
		if ready {
			return nil
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement); err != nil {
				return err
			}
		}
		return nil
	})
}

func schemaReady(ctx context.Context) (bool, error) {
	value, err := DB().GetValue(ctx, `
		select
		  exists(select 1 from information_schema.tables where table_schema='dashboard' and table_name='app_behavior_events') and
		  (select count(*) = 19 from information_schema.columns where table_schema='dashboard' and table_name='app_behavior_events' and column_name in (
		    'id','schema_version','event_id','user_id','mini_session_id','page_view_id','page_id','event_type','trigger_id',
		    'source_page_id','occurred_at','device_id','value','app_version','trace_id','received_at','created_at','updated_at','deleted'
		  )) and
		  (select count(*) = 14 from information_schema.columns where table_schema='dashboard' and table_name='app_behavior_events'
		    and is_nullable='NO' and column_name in (
		      'id','schema_version','event_id','user_id','mini_session_id','page_id','event_type','trigger_id','occurred_at',
		      'app_version','received_at','created_at','updated_at','deleted'
		    )) and
		  (select count(*) = 5 from information_schema.columns where table_schema='dashboard' and table_name='app_behavior_events'
		    and column_default is not null and column_name in ('schema_version','received_at','created_at','updated_at','deleted')) and
		  exists(select 1 from pg_constraint where conrelid=to_regclass('dashboard.app_behavior_events') and contype='p' and pg_get_constraintdef(oid)='PRIMARY KEY (id)') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='uq_app_behavior_events_event_id' and indexdef like 'CREATE UNIQUE INDEX% (event_id)') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='idx_app_behavior_events_user_time' and indexdef like '%(user_id, occurred_at)%') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='idx_app_behavior_events_session_time' and indexdef like '%(mini_session_id, occurred_at)%') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='idx_app_behavior_events_page_time' and indexdef like '%(page_id, occurred_at)%') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='idx_app_behavior_events_page_view_time' and indexdef like '%(page_view_id, occurred_at)%') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='idx_app_behavior_events_trigger_time' and indexdef like '%(trigger_id, occurred_at)%') and
		  exists(select 1 from pg_indexes where schemaname='dashboard' and indexname='idx_app_behavior_events_received_at' and indexdef like '%(received_at)%') and
		  exists(select 1 from pg_constraint where conrelid=to_regclass('dashboard.app_behavior_events') and conname='app_behavior_events_schema_version_check' and pg_get_constraintdef(oid) like '%schema_version = 1%') and
		  exists(select 1 from pg_constraint where conrelid=to_regclass('dashboard.app_behavior_events') and conname='app_behavior_events_event_type_check'
		    and pg_get_constraintdef(oid) like '%enter%' and pg_get_constraintdef(oid) like '%leave%' and pg_get_constraintdef(oid) like '%action%') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='chat_messages' and column_name='idempotency_key') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='chat_messages' and column_name='card_json') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='backend_tasks' and column_name='external_task_id') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='backend_tasks' and column_name='progress_percent') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='backend_tasks' and column_name='card_json') and
		  exists(select 1 from information_schema.columns where table_schema='agent' and table_name='agent_messages' and column_name='owner_user_id') and
		  exists(select 1 from information_schema.columns where table_schema='agent' and table_name='agent_messages' and column_name='binding_id') and
		  exists(select 1 from information_schema.columns where table_schema='agent' and table_name='agent_media_assets' and column_name='owner_user_id') and
		  exists(select 1 from information_schema.columns where table_schema='agent' and table_name='agent_media_assets' and column_name='binding_id') and
		  exists(select 1 from pg_indexes where schemaname='backend' and indexname='uq_chat_messages_agent_idempotency') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='hardware_model') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='ota_status') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='hardware_public_key') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='device_sn') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='factory_batch_id') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='factory_manufactured_at') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='registration_secret_version') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='registration_secret') and
		  exists(select 1 from pg_indexes where schemaname='backend' and indexname='uq_devices_device_sn') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='last_registration_error_code') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='hardware_cleanup_status') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='devices' and column_name='last_unbind_command_id') and
		  exists(
		    select 1 from pg_constraint
		    where conrelid = 'backend.devices'::regclass
		      and conname = 'devices_hardware_cleanup_status_check'
		      and pg_get_constraintdef(oid) like '%pending%'
		  ) and
		  exists(
		    select 1 from pg_constraint
		    where conrelid = 'backend.devices'::regclass
		      and conname = 'devices_lifecycle_status_check'
		      and pg_get_constraintdef(oid) like '%provisioning%'
		  ) and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='firmware_releases' and column_name='artifact_media_asset_id') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='firmware_releases' and column_name='is_latest') and
			  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='device_licenses' and column_name='credential_media_asset_id') and
			  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='device_licenses' and column_name='provider_payload') and
			  exists(select 1 from information_schema.tables where table_schema='backend' and table_name='admin_operation_audits') and
			  exists(select 1 from information_schema.tables where table_schema='backend' and table_name='device_mqtt_inbound_events') and
			  exists(select 1 from information_schema.tables where table_schema='backend' and table_name='device_rtc_rooms') and
			  exists(select 1 from information_schema.tables where table_schema='backend' and table_name='device_rtc_callback_events') and
			  exists(select 1 from information_schema.tables where table_schema='backend' and table_name='device_tokens') and
		  exists(select 1 from information_schema.columns where table_schema='backend' and table_name='device_pairing_sessions' and column_name='operation_type')
		  and exists(select 1 from information_schema.columns where table_schema='backend' and table_name='device_mqtt_inbound_events' and column_name='command_id')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='idx_device_commands_waiting_timeout' and indexdef like '%executing%')
		  and exists(select 1 from pg_constraint where conrelid='backend.device_commands'::regclass and conname='device_commands_status_check' and pg_get_constraintdef(oid) like '%executing%')
		  and exists(select 1 from pg_constraint where conrelid='backend.device_commands'::regclass and conname='device_commands_source_check' and pg_get_constraintdef(oid) like '%vendor%')
		  and exists(select 1 from pg_constraint where conrelid='backend.devices'::regclass and conname='devices_ota_status_check' and pg_get_constraintdef(oid) like '%downloading%')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='idx_device_state_current_stale_online')
		  and exists(select 1 from information_schema.columns where table_schema='backend' and table_name='device_tokens' and column_name='proof_nonce_hash')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='uq_device_tokens_proof_nonce')
		  and exists(
		    select 1 from information_schema.columns
		    where table_schema='backend' and table_name='device_tokens'
		      and column_name='expires_at' and is_nullable='YES'
		  )
		  and not exists(
		    select 1 from backend.device_tokens
		    where revoked_at is null and deleted=false and expires_at is not null
		  )
		  and exists(
		    select 1 from pg_constraint
		    where conrelid = 'backend.device_rtc_rooms'::regclass
		      and conname = 'device_rtc_rooms_room_status_check'
		      and pg_get_constraintdef(oid) like '%closing%'
		  )
		  and exists(select 1 from information_schema.columns where table_schema='backend' and table_name='device_rtc_rooms' and column_name='auto_leave_at')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='idx_device_rtc_rooms_auto_leave')
		  and exists(select 1 from information_schema.tables where table_schema='backend' and table_name='vendor_test_tokens')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='uq_users_mobile_active')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='uq_auth_identities_phone_subject_active')
		  and exists(select 1 from pg_indexes where schemaname='backend' and indexname='uq_auth_identities_user_phone_active')
	`)
	if err != nil {
		return false, err
	}
	return value.Bool(), nil
}
