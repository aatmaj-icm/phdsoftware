CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(150) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(30) NOT NULL,
    name VARCHAR(150) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE lookup_values (
    id BIGSERIAL PRIMARY KEY,
    lookup_code VARCHAR(50) NOT NULL,
    value_code VARCHAR(50) NOT NULL,
    label VARCHAR(100) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    UNIQUE (lookup_code, value_code)
);

CREATE TABLE faculties (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    description VARCHAR(150) NOT NULL,
    dean_name VARCHAR(75) NOT NULL DEFAULT '',
    recognition_date DATE,
    mobile VARCHAR(15) NOT NULL DEFAULT '',
    email VARCHAR(150) NOT NULL DEFAULT '',
    address_line1 VARCHAR(100) NOT NULL DEFAULT '',
    address_line2 VARCHAR(100) NOT NULL DEFAULT '',
    address_line3 VARCHAR(100) NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX faculties_description_active_uidx ON faculties (description) WHERE deleted_at IS NULL;
CREATE INDEX faculties_deleted_at_idx ON faculties (deleted_at);

CREATE TABLE subjects (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    name VARCHAR(100) NOT NULL,
    faculty_id BIGINT NOT NULL REFERENCES faculties (id),
    recognition_year DATE,
    code VARCHAR(50) NOT NULL,
    description VARCHAR(150) NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX subjects_code_active_uidx ON subjects (code) WHERE deleted_at IS NULL;
CREATE INDEX subjects_faculty_idx ON subjects (faculty_id);
CREATE INDEX subjects_deleted_at_idx ON subjects (deleted_at);

CREATE TABLE research_centres (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(50) NOT NULL,
    hoi_name VARCHAR(100) NOT NULL DEFAULT '',
    address_line1 VARCHAR(100) NOT NULL DEFAULT '',
    address_line2 VARCHAR(100) NOT NULL DEFAULT '',
    address_line3 VARCHAR(100) NOT NULL DEFAULT '',
    faculty_id BIGINT NOT NULL REFERENCES faculties (id),
    description VARCHAR(150) NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX research_centres_code_active_uidx ON research_centres (code) WHERE deleted_at IS NULL;
CREATE INDEX research_centres_faculty_idx ON research_centres (faculty_id);
CREATE INDEX research_centres_deleted_at_idx ON research_centres (deleted_at);

CREATE TABLE research_centre_subjects (
    research_centre_id BIGINT NOT NULL REFERENCES research_centres (id),
    subject_id BIGINT NOT NULL REFERENCES subjects (id),
    PRIMARY KEY (research_centre_id, subject_id)
);
CREATE INDEX research_centre_subjects_subject_idx ON research_centre_subjects (subject_id);

CREATE TABLE fees (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    faculty_id BIGINT NOT NULL REFERENCES faculties (id),
    subject_id BIGINT NOT NULL REFERENCES subjects (id),
    category_code VARCHAR(50) NOT NULL,
    tuition_fee NUMERIC,
    eligibility_fee NUMERIC,
    status_code VARCHAR(50) NOT NULL DEFAULT '',
    english_proficiency_fee NUMERIC,
    medical_insurance_fee NUMERIC,
    registration_fee NUMERIC,
    registration_status_code VARCHAR(50) NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX fees_fac_sub_cat_active_uidx
    ON fees (faculty_id, subject_id, category_code) WHERE deleted_at IS NULL;
CREATE INDEX fees_deleted_at_idx ON fees (deleted_at);

CREATE TABLE guides (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    last_name VARCHAR(100) NOT NULL DEFAULT '',
    first_name VARCHAR(100) NOT NULL DEFAULT '',
    middle_name VARCHAR(100) NOT NULL DEFAULT '',
    name VARCHAR(150) NOT NULL DEFAULT '',
    mobile VARCHAR(15) NOT NULL DEFAULT '',
    email VARCHAR(100) NOT NULL DEFAULT '',
    address1 VARCHAR(100) NOT NULL DEFAULT '',
    phone VARCHAR(15) NOT NULL DEFAULT '',
    address2 VARCHAR(100) NOT NULL DEFAULT '',
    college_address VARCHAR(100) NOT NULL DEFAULT '',
    faculty_id BIGINT NOT NULL REFERENCES faculties (id),
    organization VARCHAR(100) NOT NULL DEFAULT '',
    research_centre_id BIGINT REFERENCES research_centres (id),
    designation VARCHAR(100) NOT NULL DEFAULT '',
    gender_code VARCHAR(50) NOT NULL DEFAULT '',
    last_degree VARCHAR(100) NOT NULL DEFAULT '',
    date_of_birth DATE,
    position_id VARCHAR(50) NOT NULL DEFAULT '',
    bank_account_type_code VARCHAR(50) NOT NULL DEFAULT '',
    bank_city VARCHAR(100) NOT NULL DEFAULT '',
    bank_account_no VARCHAR(30) NOT NULL DEFAULT '',
    ifsc_code VARCHAR(100) NOT NULL DEFAULT '',
    bank_name VARCHAR(100) NOT NULL DEFAULT '',
    branch_name VARCHAR(100) NOT NULL DEFAULT '',
    previous_experience VARCHAR(100) NOT NULL DEFAULT '',
    is_barred_code VARCHAR(50) NOT NULL DEFAULT '',
    is_employee BOOLEAN NOT NULL DEFAULT FALSE,
    max_scholars INT NOT NULL DEFAULT 0,
    recognition_date DATE
);
CREATE INDEX guides_faculty_idx ON guides (faculty_id);
CREATE INDEX guides_centre_idx ON guides (research_centre_id);
CREATE INDEX guides_deleted_at_idx ON guides (deleted_at);

CREATE TABLE guide_subjects (
    guide_id BIGINT NOT NULL REFERENCES guides (id),
    subject_id BIGINT NOT NULL REFERENCES subjects (id),
    PRIMARY KEY (guide_id, subject_id)
);
CREATE INDEX guide_subjects_subject_idx ON guide_subjects (subject_id);

CREATE TABLE co_guides (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    last_name VARCHAR(100) NOT NULL DEFAULT '',
    first_name VARCHAR(100) NOT NULL DEFAULT '',
    middle_name VARCHAR(100) NOT NULL DEFAULT '',
    mobile VARCHAR(15) NOT NULL DEFAULT '',
    email VARCHAR(100) NOT NULL DEFAULT '',
    status_code VARCHAR(50) NOT NULL DEFAULT '',
    designation VARCHAR(100) NOT NULL,
    organisation VARCHAR(100) NOT NULL,
    gender_code VARCHAR(50) NOT NULL,
    address_line1 VARCHAR(100) NOT NULL DEFAULT '',
    address_line2 VARCHAR(100) NOT NULL DEFAULT '',
    address_line3 VARCHAR(100) NOT NULL DEFAULT '',
    phone VARCHAR(15) NOT NULL,
    mobile_alt VARCHAR(15) NOT NULL,
    email_alt VARCHAR(100) NOT NULL,
    account_type_code VARCHAR(50) NOT NULL,
    account_no VARCHAR(30) NOT NULL DEFAULT '',
    bank_name VARCHAR(100) NOT NULL,
    ifs_code VARCHAR(100) NOT NULL,
    branch_name VARCHAR(100) NOT NULL,
    branch_city VARCHAR(100) NOT NULL
);
CREATE INDEX co_guides_deleted_at_idx ON co_guides (deleted_at);

CREATE TABLE referees (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    last_name VARCHAR(100) NOT NULL DEFAULT '',
    first_name VARCHAR(100) NOT NULL DEFAULT '',
    middle_name VARCHAR(100) NOT NULL DEFAULT '',
    mobile VARCHAR(15) NOT NULL DEFAULT '',
    email VARCHAR(100) NOT NULL DEFAULT '',
    status_code VARCHAR(50) NOT NULL DEFAULT '',
    designation VARCHAR(100) NOT NULL,
    organisation VARCHAR(100) NOT NULL,
    gender_code VARCHAR(50) NOT NULL,
    address_line1 VARCHAR(100) NOT NULL DEFAULT '',
    address_line2 VARCHAR(100) NOT NULL DEFAULT '',
    address_line3 VARCHAR(100) NOT NULL DEFAULT '',
    phone VARCHAR(15) NOT NULL,
    mobile_alt VARCHAR(15) NOT NULL,
    email_alt VARCHAR(100) NOT NULL,
    account_type_code VARCHAR(50) NOT NULL,
    account_no VARCHAR(30) NOT NULL DEFAULT '',
    bank_name VARCHAR(100) NOT NULL,
    ifs_code VARCHAR(100) NOT NULL,
    branch_name VARCHAR(100) NOT NULL,
    branch_city VARCHAR(100) NOT NULL,
    faculty_id BIGINT NOT NULL REFERENCES faculties (id)
);
CREATE INDEX referees_faculty_idx ON referees (faculty_id);
CREATE INDEX referees_deleted_at_idx ON referees (deleted_at);

CREATE TABLE scholars (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT,
    last_name VARCHAR(100) NOT NULL DEFAULT '',
    first_name VARCHAR(100) NOT NULL DEFAULT '',
    middle_name VARCHAR(100) NOT NULL DEFAULT '',
    name VARCHAR(100) NOT NULL DEFAULT '',
    description VARCHAR(100) NOT NULL DEFAULT '',
    address VARCHAR(100) NOT NULL DEFAULT '',
    city VARCHAR(100) NOT NULL DEFAULT '',
    state VARCHAR(100) NOT NULL DEFAULT '',
    country VARCHAR(100) NOT NULL DEFAULT '',
    pin VARCHAR(15) NOT NULL DEFAULT '',
    phone VARCHAR(15) NOT NULL DEFAULT '',
    mobile VARCHAR(15) NOT NULL DEFAULT '',
    email VARCHAR(100) NOT NULL DEFAULT '',
    aadhaar_no VARCHAR(20) NOT NULL DEFAULT '',
    prn VARCHAR(20) NOT NULL,
    is_employee BOOLEAN NOT NULL DEFAULT FALSE,
    orchid_id VARCHAR(30) NOT NULL DEFAULT '',
    file_no VARCHAR(15) NOT NULL,
    scholarship VARCHAR(30) NOT NULL DEFAULT '',
    personal_detail_comment VARCHAR(30) NOT NULL DEFAULT '',
    gender_code VARCHAR(50) NOT NULL DEFAULT '',
    category_code VARCHAR(50) NOT NULL DEFAULT '',
    case_no VARCHAR(15) NOT NULL DEFAULT '',
    year_of_admission VARCHAR(15) NOT NULL DEFAULT '',
    date_of_provisional_admission DATE,
    registration_status_code VARCHAR(50) NOT NULL DEFAULT '',
    mode_code VARCHAR(50) NOT NULL DEFAULT '',
    faculty_id BIGINT REFERENCES faculties (id),
    subject_id BIGINT REFERENCES subjects (id),
    research_centre_id BIGINT REFERENCES research_centres (id),
    guide_id BIGINT REFERENCES guides (id),
    tuition_fee NUMERIC,
    program_detail_comment VARCHAR(150) NOT NULL DEFAULT '',
    merit_list_no VARCHAR(15) NOT NULL DEFAULT '',
    registration_comment VARCHAR(150) NOT NULL DEFAULT '',
    total_fee NUMERIC,
    fee_concession NUMERIC,
    actual_fee_due NUMERIC,
    eligibility_fee NUMERIC,
    eligibility_status_code VARCHAR(50) NOT NULL DEFAULT '',
    additional_qualification VARCHAR(50) NOT NULL DEFAULT '',
    result_status_code VARCHAR(50) NOT NULL DEFAULT '',
    result_date DATE,
    result_grade VARCHAR(20) NOT NULL DEFAULT '',
    university_exam_date DATE,
    course_work_comment VARCHAR(150) NOT NULL DEFAULT '',
    head_of_department VARCHAR(100) NOT NULL DEFAULT '',
    senior_faculty_member1 VARCHAR(100) NOT NULL DEFAULT '',
    senior_faculty_member2 VARCHAR(100) NOT NULL DEFAULT '',
    date_of_pre_submission_rac DATE,
    date_of_guide_report DATE,
    date_of_rac1 DATE,
    date_of_rac2 DATE,
    date_of_rac3 DATE,
    date_of_rac4 DATE,
    date_of_rac5 DATE,
    date_of_rac6 DATE,
    date_of_rac7 DATE,
    date_of_rac8 DATE,
    date_of_rac9 DATE,
    date_of_rac10 DATE,
    research_comment VARCHAR(150) NOT NULL DEFAULT '',
    date_of_referee_panel_approval DATE,
    referee1_id BIGINT REFERENCES referees (id),
    referee2_id BIGINT REFERENCES referees (id),
    referee3_id BIGINT REFERENCES referees (id),
    referee_comments VARCHAR(100) NOT NULL DEFAULT '',
    is_thesis_compliance_required BOOLEAN NOT NULL DEFAULT FALSE,
    title_of_thesis VARCHAR(150) NOT NULL DEFAULT '',
    date_of_thesis_submission DATE,
    date_of_synopsis_communication DATE,
    date_of_thesis_communication DATE,
    date_of_revival_of_referee1_report DATE,
    date_of_revival_of_referee2_report DATE,
    referee_report_compliance_required BOOLEAN NOT NULL DEFAULT FALSE,
    date_of_final_guide_report DATE,
    date_of_remuneration_paid_to_referee1 DATE,
    date_of_remuneration_paid_to_referee2 DATE,
    thesis_comments VARCHAR(150) NOT NULL DEFAULT '',
    date_of_viva_examination DATE,
    viva_chair_person VARCHAR(150) NOT NULL DEFAULT '',
    venue VARCHAR(150) NOT NULL DEFAULT '',
    viva_examiner VARCHAR(100) NOT NULL DEFAULT '',
    date_of_receivable_of_viva_examination_report DATE,
    date_of_remuneration_paid_to_examiner DATE,
    viva_comments VARCHAR(120) NOT NULL DEFAULT '',
    status_code VARCHAR(50) NOT NULL DEFAULT '',
    date_of_notification DATE,
    notification_document DATE,
    date_of_honorarium_paid_to_guide DATE,
    date_of_award_during_convocation DATE,
    date_of_award DATE,
    awarded_file_no VARCHAR(50) NOT NULL DEFAULT '',
    degree_certificate VARCHAR(150) NOT NULL DEFAULT '',
    date_of_thesis_updation_at_shodh_ganga DATE,
    thesis_url_at_shodh_ganga VARCHAR(100) NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX scholars_prn_active_uidx ON scholars (prn) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX scholars_file_no_active_uidx ON scholars (file_no) WHERE deleted_at IS NULL;
CREATE INDEX scholars_guide_idx ON scholars (guide_id);
CREATE INDEX scholars_faculty_idx ON scholars (faculty_id);
CREATE INDEX scholars_subject_idx ON scholars (subject_id);
CREATE INDEX scholars_centre_idx ON scholars (research_centre_id);
CREATE INDEX scholars_deleted_at_idx ON scholars (deleted_at);

CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    actor_id BIGINT,
    action VARCHAR(20) NOT NULL,
    entity VARCHAR(80) NOT NULL,
    entity_id BIGINT NOT NULL,
    before JSONB,
    after JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity, entity_id);

CREATE TABLE documents (
    id BIGSERIAL PRIMARY KEY,
    master_type VARCHAR(50) NOT NULL,
    master_id BIGINT NOT NULL,
    category VARCHAR(100) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    uploaded_by BIGINT,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by BIGINT
);
CREATE INDEX documents_master_idx ON documents (master_type, master_id);
CREATE INDEX documents_deleted_at_idx ON documents (deleted_at);
