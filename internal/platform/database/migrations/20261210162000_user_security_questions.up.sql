IF OBJECT_ID('user_security_questions', 'U') IS NULL
BEGIN
    CREATE TABLE user_security_questions (
        id UNIQUEIDENTIFIER PRIMARY KEY DEFAULT NEWSEQUENTIALID(),
        user_id UNIQUEIDENTIFIER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
        question_order TINYINT NOT NULL CHECK (question_order IN (1, 2, 3)),
        question VARCHAR(255) NOT NULL,
        answer_hash VARCHAR(255) NOT NULL,
        created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
        updated_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
        UNIQUE (user_id, question_order)
    );
    CREATE INDEX idx_user_security_questions_user ON user_security_questions (user_id);
END;
