-- Migration 0001 down: drops every table the baseline creates, in
-- reverse order so no child outlives the parent its foreign key names.
-- Exercised by TestShippedMigrations_RoundTrip; there is no production
-- rollback path, and this file is frozen with its .up.sql.

DROP TABLE IF EXISTS match_markers;
-- statement-end
DROP TABLE IF EXISTS roster_members;
-- statement-end
DROP TABLE IF EXISTS received_focus_items;
-- statement-end
DROP TABLE IF EXISTS self_review_focus_items;
-- statement-end
DROP TABLE IF EXISTS share_export_matches;
-- statement-end
DROP TABLE IF EXISTS share_exports;
-- statement-end
DROP TABLE IF EXISTS self_review_note_moments;
-- statement-end
DROP TABLE IF EXISTS self_review_note_extra_tags;
-- statement-end
DROP TABLE IF EXISTS self_review_note_focus_tags;
-- statement-end
DROP TABLE IF EXISTS self_review_notes;
-- statement-end
DROP TABLE IF EXISTS self_review_matches;
-- statement-end
DROP TABLE IF EXISTS self_reviews;
-- statement-end
DROP TABLE IF EXISTS coach_session_focus_items;
-- statement-end
DROP TABLE IF EXISTS coach_session_matches;
-- statement-end
DROP TABLE IF EXISTS coach_sessions;
-- statement-end
DROP TABLE IF EXISTS coach_return_decisions;
-- statement-end
DROP TABLE IF EXISTS coach_returns;
-- statement-end
DROP TABLE IF EXISTS match_coach_note_extra_tags;
-- statement-end
DROP TABLE IF EXISTS match_coach_note_moments;
-- statement-end
DROP TABLE IF EXISTS match_coach_note_focus_tags;
-- statement-end
DROP TABLE IF EXISTS match_coach_notes;
-- statement-end
DROP TABLE IF EXISTS coach_focus_items;
-- statement-end
DROP TABLE IF EXISTS coach_note_moment_focus_tags;
-- statement-end
DROP TABLE IF EXISTS coach_note_moments;
-- statement-end
DROP TABLE IF EXISTS coach_note_extra_tags;
-- statement-end
DROP TABLE IF EXISTS coach_note_focus_tags;
-- statement-end
DROP TABLE IF EXISTS coach_notes;
-- statement-end
DROP TABLE IF EXISTS coach_players;
-- statement-end
DROP TABLE IF EXISTS user_match_rank_modifiers;
-- statement-end
DROP TABLE IF EXISTS user_match_sr;
-- statement-end
DROP TABLE IF EXISTS user_match_hero_stats;
-- statement-end
DROP TABLE IF EXISTS user_match_heroes;
-- statement-end
DROP TABLE IF EXISTS user_match_data;
-- statement-end
DROP TABLE IF EXISTS confirmed_field_readings;
-- statement-end
DROP TABLE IF EXISTS screenshot_field_evidence;
-- statement-end
DROP TABLE IF EXISTS screenshot_images;
-- statement-end
DROP TABLE IF EXISTS history_screenshots;
-- statement-end
DROP TABLE IF EXISTS all_heroes_screenshots;
-- statement-end
DROP TABLE IF EXISTS failed_files;
-- statement-end
DROP TABLE IF EXISTS ignored_screenshots;
-- statement-end
DROP TABLE IF EXISTS ingested_files;
-- statement-end
DROP TABLE IF EXISTS match_play_mode;
-- statement-end
DROP TABLE IF EXISTS match_queue;
-- statement-end
DROP TABLE IF EXISTS match_reviews;
-- statement-end
DROP TABLE IF EXISTS duplicate_matches;
-- statement-end
DROP TABLE IF EXISTS ambiguous_candidates;
-- statement-end
DROP TABLE IF EXISTS unknown_screenshots;
-- statement-end
DROP TABLE IF EXISTS acknowledged_reference_gaps;
-- statement-end
DROP TABLE IF EXISTS hidden_matches;
-- statement-end
DROP TABLE IF EXISTS pinned_matches;
-- statement-end
DROP TABLE IF EXISTS match_annotation_tags;
-- statement-end
DROP TABLE IF EXISTS match_annotation_members;
-- statement-end
DROP TABLE IF EXISTS match_annotation_throwers;
-- statement-end
DROP TABLE IF EXISTS match_annotation_leavers;
-- statement-end
DROP TABLE IF EXISTS match_moments;
-- statement-end
DROP TABLE IF EXISTS moment_images;
-- statement-end
DROP TABLE IF EXISTS match_annotations;
-- statement-end
DROP TABLE IF EXISTS rank_sr;
-- statement-end
DROP TABLE IF EXISTS rank_modifiers;
-- statement-end
DROP TABLE IF EXISTS rank_screenshots;
-- statement-end
DROP TABLE IF EXISTS personal_hero_stats;
-- statement-end
DROP TABLE IF EXISTS personal_screenshots;
-- statement-end
DROP TABLE IF EXISTS teams_hero_stats;
-- statement-end
DROP TABLE IF EXISTS teams_screenshots;
-- statement-end
DROP TABLE IF EXISTS summary_heroes_played;
-- statement-end
DROP TABLE IF EXISTS summary_screenshots;
-- statement-end
DROP TABLE IF EXISTS screenshots_dirs;
-- statement-end
