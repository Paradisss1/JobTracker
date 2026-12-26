-- +goose Up
CREATE TABLE applications
(
    id         UUID PRIMARY KEY,
    company    TEXT        NOT NULL,
    position   TEXT        NOT NULL,
    url        TEXT        NOT NULL,
    salary_min BIGINT
        CONSTRAINT chk_applications_salary_min CHECK (salary_min >= 0),
    salary_max BIGINT
        CONSTRAINT chk_applications_salary_max CHECK (salary_max >= 0),
    status     TEXT        NOT NULL
        CONSTRAINT chk_applications_status CHECK (
            status IN (
                       'applied',
                       'screening',
                       'technical',
                       'final',
                       'offer',
                       'rejected'
                )
            ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_applications_salary_range
        CHECK (salary_min <= salary_max)
);

-- +goose Down
DROP TABLE applications;