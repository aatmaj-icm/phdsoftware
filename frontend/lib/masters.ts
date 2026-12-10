import { z } from "zod";

export type Field = {
  name: string;
  label: string;
  type: "text" | "textarea" | "number" | "date" | "checkbox" | "lookup" | "static";
  required?: boolean;
  max?: number;
  lookup?: string;
  staticCode?: string;
  section?: string;
};

export type MasterConfig = {
  key: string;
  title: string;
  plural: string;
  columns: { key: string; label: string }[];
  fields: Field[];
  subjects?: boolean;
};

const text = (
  name: string,
  label: string,
  max: number,
  opts: { required?: boolean; section?: string; textarea?: boolean } = {},
): Field => ({
  name,
  label,
  type: opts.textarea ? "textarea" : "text",
  max,
  required: opts.required,
  section: opts.section,
});

const date = (name: string, label: string, section?: string): Field => ({
  name,
  label,
  type: "date",
  section,
});

const num = (name: string, label: string, section?: string): Field => ({
  name,
  label,
  type: "number",
  section,
});

const lookup = (name: string, label: string, resource: string, required = false, section?: string): Field => ({
  name,
  label,
  type: "lookup",
  lookup: resource,
  required,
  section,
});

const stat = (name: string, label: string, code: string, required = false, section?: string): Field => ({
  name,
  label,
  type: "static",
  staticCode: code,
  required,
  section,
});

const check = (name: string, label: string, section?: string): Field => ({
  name,
  label,
  type: "checkbox",
  section,
});

const personBank = (section: string, withFaculty: boolean): Field[] => [
  text("last_name", "Last name", 100, { section }),
  text("first_name", "First name", 100, { section }),
  text("middle_name", "Middle name", 100, { section }),
  text("mobile", "Mobile", 15, { section }),
  text("email", "Email", 100, { section }),
  stat("status_code", "Status", "referee_status", false, section),
  text("designation", "Designation", 100, { required: true, section }),
  text("organisation", "Organisation", 100, { required: true, section }),
  stat("gender_code", "Gender", "gender", true, section),
  ...(withFaculty ? [lookup("faculty_id", "Faculty", "faculties", true, section)] : []),
  text("address_line1", "Address line 1", 100, { section }),
  text("address_line2", "Address line 2", 100, { section }),
  text("address_line3", "Address line 3", 100, { section }),
  text("phone", "Phone", 15, { required: true, section }),
  text("mobile_alt", "Alternate mobile", 15, { required: true, section }),
  text("email_alt", "Alternate email", 100, { required: true, section }),
  stat("account_type_code", "Account type", "bank_account_type", true, section),
  text("account_no", "Account number", 30, { section }),
  text("bank_name", "Bank name", 100, { required: true, section }),
  text("ifs_code", "IFS code", 100, { required: true, section }),
  text("branch_name", "Branch name", 100, { required: true, section }),
  text("branch_city", "Branch city", 100, { required: true, section }),
];

const racDates: Field[] = Array.from({ length: 10 }, (_, i) =>
  date(`date_of_rac${i + 1}`, `RAC ${i + 1} date`, "Research-RAC"),
);

export const MASTERS: Record<string, MasterConfig> = {
  faculties: {
    key: "faculties",
    title: "Faculty",
    plural: "Faculties",
    columns: [
      { key: "description", label: "Description" },
      { key: "dean_name", label: "Dean" },
      { key: "email", label: "Email" },
    ],
    fields: [
      text("description", "Description", 150, { required: true }),
      text("dean_name", "Dean name", 75),
      date("recognition_date", "Recognition date"),
      text("mobile", "Mobile", 15),
      text("email", "Email", 150),
      text("address_line1", "Address line 1", 100),
      text("address_line2", "Address line 2", 100),
      text("address_line3", "Address line 3", 100),
    ],
  },
  subjects: {
    key: "subjects",
    title: "Subject",
    plural: "Subjects",
    columns: [
      { key: "name", label: "Name" },
      { key: "code", label: "Code" },
      { key: "description", label: "Description" },
    ],
    fields: [
      text("name", "Subject name", 100, { required: true }),
      text("code", "Code", 50, { required: true }),
      lookup("faculty_id", "Faculty", "faculties", true),
      date("recognition_year", "Recognition year"),
      text("description", "Description", 150),
    ],
  },
  "research-centres": {
    key: "research-centres",
    title: "Research centre",
    plural: "Research centres",
    subjects: true,
    columns: [
      { key: "name", label: "Name" },
      { key: "code", label: "Code" },
      { key: "hoi_name", label: "Head of institution" },
    ],
    fields: [
      text("name", "Name", 100, { required: true }),
      text("code", "Code", 50, { required: true }),
      lookup("faculty_id", "Faculty", "faculties", true),
      text("hoi_name", "Head of institution", 100),
      text("description", "Description", 150),
      text("address_line1", "Address line 1", 100),
      text("address_line2", "Address line 2", 100),
      text("address_line3", "Address line 3", 100),
    ],
  },
  fees: {
    key: "fees",
    title: "Fees",
    plural: "Fees",
    columns: [
      { key: "category_code", label: "Category" },
      { key: "status_code", label: "Status" },
      { key: "tuition_fee", label: "Tuition" },
    ],
    fields: [
      lookup("faculty_id", "Faculty", "faculties", true),
      lookup("subject_id", "Subject", "subjects", true),
      stat("category_code", "Category", "category", true),
      stat("status_code", "Status", "fees_status"),
      stat("registration_status_code", "Registration status", "fees_status"),
      num("tuition_fee", "Tuition fee"),
      num("eligibility_fee", "Eligibility fee"),
      num("english_proficiency_fee", "English proficiency fee"),
      num("medical_insurance_fee", "Medical insurance fee"),
      num("registration_fee", "Registration fee"),
    ],
  },
  guides: {
    key: "guides",
    title: "Guide",
    plural: "Guides",
    subjects: true,
    columns: [
      { key: "name", label: "Name" },
      { key: "email", label: "Email" },
      { key: "max_scholars", label: "Max scholars" },
    ],
    fields: [
      text("first_name", "First name", 100, { section: "Person" }),
      text("middle_name", "Middle name", 100, { section: "Person" }),
      text("last_name", "Last name", 100, { section: "Person" }),
      text("name", "Display name", 150, { section: "Person" }),
      text("mobile", "Mobile", 15, { section: "Person" }),
      text("phone", "Phone", 15, { section: "Person" }),
      text("email", "Email", 100, { section: "Person" }),
      stat("gender_code", "Gender", "gender", false, "Person"),
      date("date_of_birth", "Date of birth", "Person"),
      lookup("faculty_id", "Faculty", "faculties", true, "Appointment"),
      lookup("research_centre_id", "Research centre", "research-centres", false, "Appointment"),
      text("organization", "Organization", 100, { section: "Appointment" }),
      text("designation", "Designation", 100, { section: "Appointment" }),
      text("position_id", "Position id", 50, { section: "Appointment" }),
      text("last_degree", "Last degree", 100, { section: "Appointment" }),
      text("previous_experience", "Previous experience", 100, { section: "Appointment" }),
      stat("is_barred_code", "Is barred", "guide_barred", false, "Appointment"),
      check("is_employee", "Employee", "Appointment"),
      num("max_scholars", "Max scholars", "Appointment"),
      date("recognition_date", "Recognition date", "Appointment"),
      text("address1", "Address 1", 100, { section: "Address" }),
      text("address2", "Address 2", 100, { section: "Address" }),
      text("college_address", "College address", 100, { section: "Address" }),
      stat("bank_account_type_code", "Account type", "bank_account_type", false, "Bank"),
      text("bank_account_no", "Account number", 30, { section: "Bank" }),
      text("ifsc_code", "IFSC code", 100, { section: "Bank" }),
      text("bank_name", "Bank name", 100, { section: "Bank" }),
      text("branch_name", "Branch name", 100, { section: "Bank" }),
      text("bank_city", "Bank city", 100, { section: "Bank" }),
    ],
  },
  "co-guides": {
    key: "co-guides",
    title: "Co-guide",
    plural: "Co-guides",
    columns: [
      { key: "first_name", label: "First name" },
      { key: "last_name", label: "Last name" },
      { key: "organisation", label: "Organisation" },
    ],
    fields: personBank("Details", false),
  },
  referees: {
    key: "referees",
    title: "Referee",
    plural: "Referees",
    columns: [
      { key: "first_name", label: "First name" },
      { key: "last_name", label: "Last name" },
      { key: "organisation", label: "Organisation" },
    ],
    fields: personBank("Details", true),
  },
  scholars: {
    key: "scholars",
    title: "Scholar",
    plural: "Scholars",
    columns: [
      { key: "name", label: "Name" },
      { key: "prn", label: "PRN" },
      { key: "file_no", label: "File no" },
      { key: "title_of_thesis", label: "Thesis" },
    ],
    fields: [
      text("last_name", "Last name", 100, { section: "Personal" }),
      text("first_name", "First name", 100, { section: "Personal" }),
      text("middle_name", "Middle name", 100, { section: "Personal" }),
      text("name", "Name", 100, { section: "Personal" }),
      text("description", "Description", 100, { section: "Personal" }),
      text("address", "Address", 100, { section: "Personal" }),
      text("city", "City", 100, { section: "Personal" }),
      text("state", "State", 100, { section: "Personal" }),
      text("country", "Country", 100, { section: "Personal" }),
      text("pin", "PIN", 15, { section: "Personal" }),
      text("phone", "Phone", 15, { section: "Personal" }),
      text("mobile", "Mobile", 15, { section: "Personal" }),
      text("email", "Email", 100, { section: "Personal" }),
      text("aadhaar_no", "Aadhaar number", 20, { section: "Personal" }),
      text("prn", "PRN", 20, { required: true, section: "Personal" }),
      check("is_employee", "Employee", "Personal"),
      text("orchid_id", "ORCID", 30, { section: "Personal" }),
      text("file_no", "File number", 15, { required: true, section: "Personal" }),
      text("scholarship", "Scholarship", 30, { section: "Personal" }),
      text("personal_detail_comment", "Personal comment", 30, { section: "Personal" }),
      stat("gender_code", "Gender", "gender", false, "Personal"),
      stat("category_code", "Category", "category", false, "Personal"),
      text("case_no", "Case number", 15, { section: "Program" }),
      text("year_of_admission", "Year of admission", 15, { section: "Program" }),
      date("date_of_provisional_admission", "Provisional admission", "Program"),
      stat("registration_status_code", "Registration status", "registration_status", false, "Program"),
      stat("mode_code", "Mode", "mode", false, "Program"),
      lookup("faculty_id", "Faculty", "faculties", false, "Program"),
      lookup("subject_id", "Subject", "subjects", false, "Program"),
      lookup("research_centre_id", "Research centre", "research-centres", false, "Program"),
      lookup("guide_id", "Guide", "guides", false, "Program"),
      num("tuition_fee", "Tuition fee", "Program"),
      text("program_detail_comment", "Program comment", 150, { section: "Program", textarea: true }),
      text("merit_list_no", "Merit list number", 15, { section: "Program" }),
      text("registration_comment", "Registration comment", 150, { section: "Program", textarea: true }),
      num("total_fee", "Total fee", "Fees"),
      num("fee_concession", "Fee concession", "Fees"),
      num("actual_fee_due", "Actual fee due", "Fees"),
      num("eligibility_fee", "Eligibility fee", "Fees"),
      stat("eligibility_status_code", "Eligibility status", "eligibility_status", false, "Fees"),
      text("additional_qualification", "Additional qualification", 50, { section: "Coursework" }),
      stat("result_status_code", "Result status", "result_status", false, "Coursework"),
      date("result_date", "Result date", "Coursework"),
      text("result_grade", "Result grade", 20, { section: "Coursework" }),
      date("university_exam_date", "University exam date", "Coursework"),
      text("course_work_comment", "Coursework comment", 150, { section: "Coursework", textarea: true }),
      text("head_of_department", "Head of department", 100, { section: "Research-RAC" }),
      text("senior_faculty_member1", "Senior faculty member 1", 100, { section: "Research-RAC" }),
      text("senior_faculty_member2", "Senior faculty member 2", 100, { section: "Research-RAC" }),
      date("date_of_pre_submission_rac", "Pre-submission RAC", "Research-RAC"),
      date("date_of_guide_report", "Guide report", "Research-RAC"),
      ...racDates,
      text("research_comment", "Research comment", 150, { section: "Research-RAC", textarea: true }),
      date("date_of_referee_panel_approval", "Referee panel approval", "Research-RAC"),
      lookup("referee1_id", "Referee 1", "referees", false, "Research-RAC"),
      lookup("referee2_id", "Referee 2", "referees", false, "Research-RAC"),
      lookup("referee3_id", "Referee 3", "referees", false, "Research-RAC"),
      text("referee_comments", "Referee comments", 100, { section: "Research-RAC" }),
      check("is_thesis_compliance_required", "Thesis compliance required", "Thesis"),
      text("title_of_thesis", "Title of thesis", 150, { section: "Thesis" }),
      date("date_of_thesis_submission", "Thesis submission", "Thesis"),
      date("date_of_synopsis_communication", "Synopsis communication", "Thesis"),
      date("date_of_thesis_communication", "Thesis communication", "Thesis"),
      date("date_of_revival_of_referee1_report", "Revival of referee 1 report", "Thesis"),
      date("date_of_revival_of_referee2_report", "Revival of referee 2 report", "Thesis"),
      check("referee_report_compliance_required", "Referee report compliance required", "Thesis"),
      date("date_of_final_guide_report", "Final guide report", "Thesis"),
      date("date_of_remuneration_paid_to_referee1", "Remuneration paid to referee 1", "Thesis"),
      date("date_of_remuneration_paid_to_referee2", "Remuneration paid to referee 2", "Thesis"),
      text("thesis_comments", "Thesis comments", 150, { section: "Thesis", textarea: true }),
      date("date_of_viva_examination", "Viva examination", "Viva"),
      text("viva_chair_person", "Chair person", 150, { section: "Viva" }),
      text("venue", "Venue", 150, { section: "Viva" }),
      text("viva_examiner", "Examiner", 100, { section: "Viva" }),
      date("date_of_receivable_of_viva_examination_report", "Viva report received", "Viva"),
      date("date_of_remuneration_paid_to_examiner", "Remuneration paid to examiner", "Viva"),
      text("viva_comments", "Viva comments", 120, { section: "Viva", textarea: true }),
      stat("status_code", "Status", "registration_status", false, "Award"),
      date("date_of_notification", "Notification date", "Award"),
      date("notification_document", "Notification document date", "Award"),
      date("date_of_honorarium_paid_to_guide", "Honorarium paid to guide", "Award"),
      date("date_of_award_during_convocation", "Award during convocation", "Award"),
      date("date_of_award", "Award date", "Award"),
      text("awarded_file_no", "Awarded file number", 50, { section: "Award" }),
      text("degree_certificate", "Degree certificate", 150, { section: "Award" }),
      date("date_of_thesis_updation_at_shodh_ganga", "Shodhganga update", "Award"),
      text("thesis_url_at_shodh_ganga", "Shodhganga URL", 100, { section: "Award" }),
    ],
  },
};

export const MASTER_ORDER = [
  "faculties",
  "subjects",
  "research-centres",
  "fees",
  "guides",
  "co-guides",
  "referees",
  "scholars",
] as const;

export type FormValues = Record<string, string | boolean>;

export function buildSchema(fields: Field[]) {
  const shape: Record<string, z.ZodTypeAny> = {};
  for (const field of fields) {
    if (field.type === "checkbox") {
      shape[field.name] = z.boolean();
      continue;
    }
    if (field.type === "number") {
      shape[field.name] = z.string().refine((value) => value === "" || !Number.isNaN(Number(value)), "Enter a number");
      continue;
    }
    shape[field.name] = z.string().superRefine((value, ctx) => {
      const trimmed = value.trim();
      if (field.required && trimmed.length === 0) {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message: `${field.label} is required` });
      }
      const limit = field.max ?? 500;
      if (trimmed.length > limit) {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message: `${field.label} is too long` });
      }
    });
  }
  return z.object(shape);
}

export function defaultValues(fields: Field[]): FormValues {
  const values: FormValues = {};
  for (const field of fields) values[field.name] = field.type === "checkbox" ? false : "";
  return values;
}

export function toForm(record: Record<string, unknown>, fields: Field[]): FormValues {
  const values = defaultValues(fields);
  for (const field of fields) {
    const raw = record[field.name];
    if (field.type === "checkbox") values[field.name] = Boolean(raw);
    else if (raw === null || raw === undefined) values[field.name] = "";
    else values[field.name] = String(raw);
  }
  return values;
}

export function toPayload(values: FormValues, fields: Field[]): Record<string, unknown> {
  const payload: Record<string, unknown> = {};
  for (const field of fields) {
    const raw = values[field.name];
    if (field.type === "checkbox") {
      payload[field.name] = Boolean(raw);
      continue;
    }
    const textValue = String(raw ?? "");
    if (field.type === "number") {
      if (field.name === "max_scholars") payload[field.name] = textValue === "" ? 0 : Number(textValue);
      else payload[field.name] = textValue === "" ? null : Number(textValue);
      continue;
    }
    if (field.type === "lookup") {
      payload[field.name] = textValue === "" ? null : Number(textValue);
      continue;
    }
    if (field.type === "date") {
      payload[field.name] = textValue === "" ? null : textValue;
      continue;
    }
    payload[field.name] = textValue;
  }
  return payload;
}

export function lookupURL(field: Field, values: FormValues): string {
  if (field.type === "static") return `/api/lookups/static/${field.staticCode}`;
  const base: Record<string, string> = {
    faculties: "/api/lookups/faculties",
    subjects: "/api/lookups/subjects",
    "research-centres": "/api/lookups/research-centres",
    guides: "/api/lookups/guides",
    referees: "/api/lookups/referees",
    "co-guides": "/api/lookups/co-guides",
  };
  const path = base[field.lookup || ""] || "/api/lookups/faculties";
  const params = new URLSearchParams();
  const faculty = values.faculty_id;
  const subject = values.subject_id;
  if (typeof faculty === "string" && faculty && ["subjects", "research-centres", "guides", "referees"].includes(field.lookup || "")) {
    params.set("faculty_id", faculty);
  }
  if (field.lookup === "guides" && typeof subject === "string" && subject) params.set("subject_id", subject);
  const query = params.toString();
  return query ? `${path}?${query}` : path;
}

export function sectionsOf(fields: Field[]): string[] {
  const seen: string[] = [];
  for (const field of fields) {
    const section = field.section || "Details";
    if (!seen.includes(section)) seen.push(section);
  }
  return seen;
}
