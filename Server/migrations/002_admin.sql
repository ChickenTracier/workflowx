ALTER TABLE users ADD COLUMN is_banned BOOLEAN DEFAULT FALSE AFTER role;
ALTER TABLE users ADD COLUMN banned_at DATETIME AFTER is_banned;
ALTER TABLE users ADD COLUMN banned_reason TEXT AFTER banned_at;

ALTER TABLE workflows ADD COLUMN is_hidden BOOLEAN DEFAULT FALSE AFTER is_public;
ALTER TABLE workflows ADD COLUMN hidden_at DATETIME AFTER is_hidden;
ALTER TABLE workflows ADD COLUMN hidden_by BIGINT AFTER hidden_at;
ALTER TABLE workflows ADD COLUMN hidden_reason TEXT AFTER hidden_by;
ALTER TABLE workflows ADD INDEX idx_workflows_hidden (is_hidden);

CREATE TABLE IF NOT EXISTS model_blocks (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    civitai_model_id INT NOT NULL UNIQUE,
    model_name VARCHAR(256),
    model_type VARCHAR(64),
    blocked_by BIGINT NOT NULL,
    reason TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (blocked_by) REFERENCES users(id),
    INDEX idx_model_blocks_model (civitai_model_id),
    INDEX idx_model_blocks_user (blocked_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS model_summaries (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    civitai_model_id INT NOT NULL UNIQUE,
    summary_text TEXT NOT NULL,
    summary_text_en TEXT,
    persona_id VARCHAR(64),
    status VARCHAR(32) DEFAULT 'pending',
    is_hidden BOOLEAN DEFAULT FALSE,
    summarized_by BIGINT NOT NULL,
    summarized_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (summarized_by) REFERENCES users(id),
    INDEX idx_model_summaries_model (civitai_model_id),
    INDEX idx_model_summaries_user (summarized_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
