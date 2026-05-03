-- Migration 012 Rollback: Dashboard API Support

DROP TABLE IF EXISTS ai_assistant_conversations CASCADE;
DROP TABLE IF EXISTS scheduled_reports CASCADE;
DROP TABLE IF EXISTS ai_error_analysis CASCADE;
DROP TABLE IF EXISTS popular_prompts CASCADE;
DROP TABLE IF EXISTS ai_model_stats CASCADE;
DROP TABLE IF EXISTS optimization_suggestions CASCADE;
DROP TABLE IF EXISTS billing_resources CASCADE;
DROP TABLE IF EXISTS alert_history CASCADE;
DROP TABLE IF EXISTS alert_rules CASCADE;

DO $$
BEGIN
    RAISE NOTICE 'Migration 012 rolled back successfully';
END $$;
