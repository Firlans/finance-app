ALTER TABLE loans
    ADD COLUMN loan_type VARCHAR(50) NOT NULL DEFAULT 'debt'
    CHECK (loan_type IN ('debt', 'receivable'));