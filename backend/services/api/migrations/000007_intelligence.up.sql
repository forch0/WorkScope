-- Phase 5: AI analyst conversations (spec §7.3 step 11, §12.6).
-- Org + user scoped; messages cascade with the conversation.
CREATE TABLE intelligence_conversations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations(id),
    user_id         uuid NOT NULL REFERENCES users(id),
    title           text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE intelligence_messages (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    conversation_id uuid NOT NULL REFERENCES intelligence_conversations(id) ON DELETE CASCADE,
    seq             int NOT NULL,
    role            text NOT NULL,
    content         jsonb NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX intelligence_conversations_owner_idx
    ON intelligence_conversations (organisation_id, user_id, updated_at DESC);
CREATE INDEX intelligence_messages_conv_idx
    ON intelligence_messages (conversation_id, seq);
