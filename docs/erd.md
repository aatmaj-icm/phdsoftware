# ERD notes

Soft-deleted masters keep their primary key. Every master has `id`, `created_at`, `updated_at`, `deleted_at`, and `deleted_by`. Uniqueness is partial: `WHERE deleted_at IS NULL`.

```
faculties
  <- subjects.faculty_id
  <- research_centres.faculty_id
  <- fees.faculty_id
  <- guides.faculty_id
  <- referees.faculty_id
  <- scholars.faculty_id

subjects
  <- fees.subject_id
  <- scholars.subject_id
  <- research_centre_subjects.subject_id   (subject on at most one live centre)
  <- guide_subjects.subject_id

research_centres
  <- guides.research_centre_id
  <- scholars.research_centre_id
  <-> subjects via research_centre_subjects (research_centre_id, subject_id) unique

guides
  <- scholars.guide_id   (live count must stay <= max_scholars when max_scholars > 0)
  <-> subjects via guide_subjects (guide_id, subject_id) unique

referees
  <- scholars.referee1_id / referee2_id / referee3_id

fees
  unique (faculty_id, subject_id, category_code) among live rows
  no child rows

co_guides
  no scholar foreign key in v1

scholars
  unique prn, unique file_no among live rows

lookup_values (lookup_code, value_code)
  referenced by *_code string columns (gender, category, fees_status, ...)

users
  role admin | data_entry | viewer

audit_logs
  actor_id, action, entity, entity_id, before jsonb, after jsonb, created_at

documents
  master_type + master_id (v1: scholar), category, file_name, file_path,
  uploaded_by, uploaded_at, deleted_at, deleted_by
```

Delete is always a soft delete. The API returns 409 when a non-deleted child or join still references the row. Fees and co-guides have no children and can be soft-deleted. Files for documents are left on disk.
