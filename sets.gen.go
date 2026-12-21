// Code generated from openapi/company-v3.json; DO NOT EDIT.

// The closed sets of values the Company API accepts, named by the document.
//
// Constants rather than a named type of their own, so one goes wherever the string goes:
// `clockster.UsersRoleEmployee` is `"employee"` and drops into the field that takes it. The
// fields stay strings, so a value the API starts answering with tomorrow reaches you as itself.
//
// Only what you send is ever closed. A set that is also read, such as an event name, has a type
// too: an alias of string, so the fields typed with it take any string and hold a value added
// after this package was built.

package clockster

// AttendanceInclude is what this field is allowed to be. One of "user", "location", "attachments".
const (
	AttendanceIncludeUser        = "user"
	AttendanceIncludeLocation    = "location"
	AttendanceIncludeAttachments = "attachments"
)

// AttendanceIncludeValues is every value of AttendanceInclude, in the order the document names
// them.
func AttendanceIncludeValues() []string {
	return []string{
		AttendanceIncludeUser,
		AttendanceIncludeLocation,
		AttendanceIncludeAttachments,
	}
}

// AttendanceSource is what this field is allowed to be. One of "device", "mobile", "frontend",
// "api", "system".
const (
	AttendanceSourceDevice   = "device"
	AttendanceSourceMobile   = "mobile"
	AttendanceSourceFrontend = "frontend"
	AttendanceSourceAPI      = "api"
	AttendanceSourceSystem   = "system"
)

// AttendanceSourceValues is every value of AttendanceSource, in the order the document names them.
func AttendanceSourceValues() []string {
	return []string{
		AttendanceSourceDevice,
		AttendanceSourceMobile,
		AttendanceSourceFrontend,
		AttendanceSourceAPI,
		AttendanceSourceSystem,
	}
}

// AttendanceStatus is what this field is allowed to be. One of "out", "in", "break".
const (
	AttendanceStatusOut   = "out"
	AttendanceStatusIn    = "in"
	AttendanceStatusBreak = "break"
)

// AttendanceStatusValues is every value of AttendanceStatus, in the order the document names them.
func AttendanceStatusValues() []string {
	return []string{
		AttendanceStatusOut,
		AttendanceStatusIn,
		AttendanceStatusBreak,
	}
}

// ChecklistsInclude is what this field is allowed to be. One of "items", "managers", "users",
// "issues", "comments", "attachments", "author".
const (
	ChecklistsIncludeItems       = "items"
	ChecklistsIncludeManagers    = "managers"
	ChecklistsIncludeUsers       = "users"
	ChecklistsIncludeIssues      = "issues"
	ChecklistsIncludeComments    = "comments"
	ChecklistsIncludeAttachments = "attachments"
	ChecklistsIncludeAuthor      = "author"
)

// ChecklistsIncludeValues is every value of ChecklistsInclude, in the order the document names
// them.
func ChecklistsIncludeValues() []string {
	return []string{
		ChecklistsIncludeItems,
		ChecklistsIncludeManagers,
		ChecklistsIncludeUsers,
		ChecklistsIncludeIssues,
		ChecklistsIncludeComments,
		ChecklistsIncludeAttachments,
		ChecklistsIncludeAuthor,
	}
}

// ChecklistsItemType is what this field is allowed to be. One of "checkbox", "boolean", "option",
// "number", "comment".
const (
	ChecklistsItemTypeCheckbox = "checkbox"
	ChecklistsItemTypeBoolean  = "boolean"
	ChecklistsItemTypeOption   = "option"
	ChecklistsItemTypeNumber   = "number"
	ChecklistsItemTypeComment  = "comment"
)

// ChecklistsItemTypeValues is every value of ChecklistsItemType, in the order the document names
// them.
func ChecklistsItemTypeValues() []string {
	return []string{
		ChecklistsItemTypeCheckbox,
		ChecklistsItemTypeBoolean,
		ChecklistsItemTypeOption,
		ChecklistsItemTypeNumber,
		ChecklistsItemTypeComment,
	}
}

// ChecklistsPriority is what this field is allowed to be. One of "low", "normal", "high".
const (
	ChecklistsPriorityLow    = "low"
	ChecklistsPriorityNormal = "normal"
	ChecklistsPriorityHigh   = "high"
)

// ChecklistsPriorityValues is every value of ChecklistsPriority, in the order the document names
// them.
func ChecklistsPriorityValues() []string {
	return []string{
		ChecklistsPriorityLow,
		ChecklistsPriorityNormal,
		ChecklistsPriorityHigh,
	}
}

// ChecklistsStatus is what this field is allowed to be. One of "created", "started", "completed",
// "incompleted", "pastdue", "pending".
const (
	ChecklistsStatusCreated     = "created"
	ChecklistsStatusStarted     = "started"
	ChecklistsStatusCompleted   = "completed"
	ChecklistsStatusIncompleted = "incompleted"
	ChecklistsStatusPastdue     = "pastdue"
	ChecklistsStatusPending     = "pending"
)

// ChecklistsStatusValues is every value of ChecklistsStatus, in the order the document names them.
func ChecklistsStatusValues() []string {
	return []string{
		ChecklistsStatusCreated,
		ChecklistsStatusStarted,
		ChecklistsStatusCompleted,
		ChecklistsStatusIncompleted,
		ChecklistsStatusPastdue,
		ChecklistsStatusPending,
	}
}

// ChecklistsType is what this field is allowed to be. One of "default", "audit".
const (
	ChecklistsTypeDefault = "default"
	ChecklistsTypeAudit   = "audit"
)

// ChecklistsTypeValues is every value of ChecklistsType, in the order the document names them.
func ChecklistsTypeValues() []string {
	return []string{
		ChecklistsTypeDefault,
		ChecklistsTypeAudit,
	}
}

// DepartmentsInclude is what this field is allowed to be. One of "managers".
const (
	DepartmentsIncludeManagers = "managers"
)

// DepartmentsIncludeValues is every value of DepartmentsInclude, in the order the document names
// them.
func DepartmentsIncludeValues() []string {
	return []string{
		DepartmentsIncludeManagers,
	}
}

// DocumentsEmploymentType is what this field is allowed to be. One of "full_time", "part_time",
// "irregular_hours", "contract_1", "contract_2", "apprenticeship", "traineeship", "piece_rate",
// "probation", "outstaffing".
const (
	DocumentsEmploymentTypeFullTime       = "full_time"
	DocumentsEmploymentTypePartTime       = "part_time"
	DocumentsEmploymentTypeIrregularHours = "irregular_hours"
	DocumentsEmploymentTypeContract1      = "contract_1"
	DocumentsEmploymentTypeContract2      = "contract_2"
	DocumentsEmploymentTypeApprenticeship = "apprenticeship"
	DocumentsEmploymentTypeTraineeship    = "traineeship"
	DocumentsEmploymentTypePieceRate      = "piece_rate"
	DocumentsEmploymentTypeProbation      = "probation"
	DocumentsEmploymentTypeOutstaffing    = "outstaffing"
)

// DocumentsEmploymentTypeValues is every value of DocumentsEmploymentType, in the order the
// document names them.
func DocumentsEmploymentTypeValues() []string {
	return []string{
		DocumentsEmploymentTypeFullTime,
		DocumentsEmploymentTypePartTime,
		DocumentsEmploymentTypeIrregularHours,
		DocumentsEmploymentTypeContract1,
		DocumentsEmploymentTypeContract2,
		DocumentsEmploymentTypeApprenticeship,
		DocumentsEmploymentTypeTraineeship,
		DocumentsEmploymentTypePieceRate,
		DocumentsEmploymentTypeProbation,
		DocumentsEmploymentTypeOutstaffing,
	}
}

// DocumentsInclude is what this field is allowed to be. One of "attachments", "signers",
// "labor_contract".
const (
	DocumentsIncludeAttachments   = "attachments"
	DocumentsIncludeSigners       = "signers"
	DocumentsIncludeLaborContract = "labor_contract"
)

// DocumentsIncludeValues is every value of DocumentsInclude, in the order the document names them.
func DocumentsIncludeValues() []string {
	return []string{
		DocumentsIncludeAttachments,
		DocumentsIncludeSigners,
		DocumentsIncludeLaborContract,
	}
}

// DocumentsParty is what this field is allowed to be. One of "employee", "counterparty".
const (
	DocumentsPartyEmployee     = "employee"
	DocumentsPartyCounterparty = "counterparty"
)

// DocumentsPartyValues is every value of DocumentsParty, in the order the document names them.
func DocumentsPartyValues() []string {
	return []string{
		DocumentsPartyEmployee,
		DocumentsPartyCounterparty,
	}
}

// DocumentsType is what this field is allowed to be. One of "passport", "cv", "diploma",
// "medical", "photo", "other", "medical_book", "employment_agreement",
// "termination_of_employment_agreement", "equipment_agreement", "application", "order",
// "supplementary_agreement", "job_description", "nda", "non_compete_agreement",
// "data_processing_agreement", "act_of_service_acceptance", "health_and_safety_briefing",
// "shift_schedule", "letter", "vacation_schedule", "contract", "agreement", "goods_release_note",
// "reconciliation_act", "return_to_supplier", "asset_transfer_act", "driver_license",
// "birth_certificate", "marriage_certificate", "divorce_certificate", "change_fio_certificate",
// "srts", "vaccination", "social_id", "disability_certificate", "large_family_certificate",
// "asp_certificate", "tech_passport", "pension", "rk_passport", "student_card", "vnzh",
// "pcr_certificate", "lbg_card", "insurance_policy", "hunter", "oralman", "attorney".
const (
	DocumentsTypePassport                         = "passport"
	DocumentsTypeCv                               = "cv"
	DocumentsTypeDiploma                          = "diploma"
	DocumentsTypeMedical                          = "medical"
	DocumentsTypePhoto                            = "photo"
	DocumentsTypeOther                            = "other"
	DocumentsTypeMedicalBook                      = "medical_book"
	DocumentsTypeEmploymentAgreement              = "employment_agreement"
	DocumentsTypeTerminationOfEmploymentAgreement = "termination_of_employment_agreement"
	DocumentsTypeEquipmentAgreement               = "equipment_agreement"
	DocumentsTypeApplication                      = "application"
	DocumentsTypeOrder                            = "order"
	DocumentsTypeSupplementaryAgreement           = "supplementary_agreement"
	DocumentsTypeJobDescription                   = "job_description"
	DocumentsTypeNda                              = "nda"
	DocumentsTypeNonCompeteAgreement              = "non_compete_agreement"
	DocumentsTypeDataProcessingAgreement          = "data_processing_agreement"
	DocumentsTypeActOfServiceAcceptance           = "act_of_service_acceptance"
	DocumentsTypeHealthAndSafetyBriefing          = "health_and_safety_briefing"
	DocumentsTypeShiftSchedule                    = "shift_schedule"
	DocumentsTypeLetter                           = "letter"
	DocumentsTypeVacationSchedule                 = "vacation_schedule"
	DocumentsTypeContract                         = "contract"
	DocumentsTypeAgreement                        = "agreement"
	DocumentsTypeGoodsReleaseNote                 = "goods_release_note"
	DocumentsTypeReconciliationAct                = "reconciliation_act"
	DocumentsTypeReturnToSupplier                 = "return_to_supplier"
	DocumentsTypeAssetTransferAct                 = "asset_transfer_act"
	DocumentsTypeDriverLicense                    = "driver_license"
	DocumentsTypeBirthCertificate                 = "birth_certificate"
	DocumentsTypeMarriageCertificate              = "marriage_certificate"
	DocumentsTypeDivorceCertificate               = "divorce_certificate"
	DocumentsTypeChangeFioCertificate             = "change_fio_certificate"
	DocumentsTypeSrts                             = "srts"
	DocumentsTypeVaccination                      = "vaccination"
	DocumentsTypeSocialID                         = "social_id"
	DocumentsTypeDisabilityCertificate            = "disability_certificate"
	DocumentsTypeLargeFamilyCertificate           = "large_family_certificate"
	DocumentsTypeAspCertificate                   = "asp_certificate"
	DocumentsTypeTechPassport                     = "tech_passport"
	DocumentsTypePension                          = "pension"
	DocumentsTypeRkPassport                       = "rk_passport"
	DocumentsTypeStudentCard                      = "student_card"
	DocumentsTypeVnzh                             = "vnzh"
	DocumentsTypePcrCertificate                   = "pcr_certificate"
	DocumentsTypeLbgCard                          = "lbg_card"
	DocumentsTypeInsurancePolicy                  = "insurance_policy"
	DocumentsTypeHunter                           = "hunter"
	DocumentsTypeOralman                          = "oralman"
	DocumentsTypeAttorney                         = "attorney"
)

// DocumentsTypeValues is every value of DocumentsType, in the order the document names them.
func DocumentsTypeValues() []string {
	return []string{
		DocumentsTypePassport,
		DocumentsTypeCv,
		DocumentsTypeDiploma,
		DocumentsTypeMedical,
		DocumentsTypePhoto,
		DocumentsTypeOther,
		DocumentsTypeMedicalBook,
		DocumentsTypeEmploymentAgreement,
		DocumentsTypeTerminationOfEmploymentAgreement,
		DocumentsTypeEquipmentAgreement,
		DocumentsTypeApplication,
		DocumentsTypeOrder,
		DocumentsTypeSupplementaryAgreement,
		DocumentsTypeJobDescription,
		DocumentsTypeNda,
		DocumentsTypeNonCompeteAgreement,
		DocumentsTypeDataProcessingAgreement,
		DocumentsTypeActOfServiceAcceptance,
		DocumentsTypeHealthAndSafetyBriefing,
		DocumentsTypeShiftSchedule,
		DocumentsTypeLetter,
		DocumentsTypeVacationSchedule,
		DocumentsTypeContract,
		DocumentsTypeAgreement,
		DocumentsTypeGoodsReleaseNote,
		DocumentsTypeReconciliationAct,
		DocumentsTypeReturnToSupplier,
		DocumentsTypeAssetTransferAct,
		DocumentsTypeDriverLicense,
		DocumentsTypeBirthCertificate,
		DocumentsTypeMarriageCertificate,
		DocumentsTypeDivorceCertificate,
		DocumentsTypeChangeFioCertificate,
		DocumentsTypeSrts,
		DocumentsTypeVaccination,
		DocumentsTypeSocialID,
		DocumentsTypeDisabilityCertificate,
		DocumentsTypeLargeFamilyCertificate,
		DocumentsTypeAspCertificate,
		DocumentsTypeTechPassport,
		DocumentsTypePension,
		DocumentsTypeRkPassport,
		DocumentsTypeStudentCard,
		DocumentsTypeVnzh,
		DocumentsTypePcrCertificate,
		DocumentsTypeLbgCard,
		DocumentsTypeInsurancePolicy,
		DocumentsTypeHunter,
		DocumentsTypeOralman,
		DocumentsTypeAttorney,
	}
}

// LocationsInclude is what this field is allowed to be. One of "managers".
const (
	LocationsIncludeManagers = "managers"
)

// LocationsIncludeValues is every value of LocationsInclude, in the order the document names them.
func LocationsIncludeValues() []string {
	return []string{
		LocationsIncludeManagers,
	}
}

// PayrollPayslipsStatus is what this field is allowed to be. One of "draft", "approved", "paid".
const (
	PayrollPayslipsStatusDraft    = "draft"
	PayrollPayslipsStatusApproved = "approved"
	PayrollPayslipsStatusPaid     = "paid"
)

// PayrollPayslipsStatusValues is every value of PayrollPayslipsStatus, in the order the document
// names them.
func PayrollPayslipsStatusValues() []string {
	return []string{
		PayrollPayslipsStatusDraft,
		PayrollPayslipsStatusApproved,
		PayrollPayslipsStatusPaid,
	}
}

// PayrollSingleAdjustmentsType is what this field is allowed to be. One of "service_charge",
// "single_addition_pre_tax", "single_addition_post_tax", "single_loan",
// "single_deduction_pre_tax", "single_deduction_post_tax", "withholding".
const (
	PayrollSingleAdjustmentsTypeServiceCharge          = "service_charge"
	PayrollSingleAdjustmentsTypeSingleAdditionPreTax   = "single_addition_pre_tax"
	PayrollSingleAdjustmentsTypeSingleAdditionPostTax  = "single_addition_post_tax"
	PayrollSingleAdjustmentsTypeSingleLoan             = "single_loan"
	PayrollSingleAdjustmentsTypeSingleDeductionPreTax  = "single_deduction_pre_tax"
	PayrollSingleAdjustmentsTypeSingleDeductionPostTax = "single_deduction_post_tax"
	PayrollSingleAdjustmentsTypeWithholding            = "withholding"
)

// PayrollSingleAdjustmentsTypeValues is every value of PayrollSingleAdjustmentsType, in the order
// the document names them.
func PayrollSingleAdjustmentsTypeValues() []string {
	return []string{
		PayrollSingleAdjustmentsTypeServiceCharge,
		PayrollSingleAdjustmentsTypeSingleAdditionPreTax,
		PayrollSingleAdjustmentsTypeSingleAdditionPostTax,
		PayrollSingleAdjustmentsTypeSingleLoan,
		PayrollSingleAdjustmentsTypeSingleDeductionPreTax,
		PayrollSingleAdjustmentsTypeSingleDeductionPostTax,
		PayrollSingleAdjustmentsTypeWithholding,
	}
}

// PermissionTemplatesRole is what this field is allowed to be. One of "admin", "employee".
const (
	PermissionTemplatesRoleAdmin    = "admin"
	PermissionTemplatesRoleEmployee = "employee"
)

// PermissionTemplatesRoleValues is every value of PermissionTemplatesRole, in the order the
// document names them.
func PermissionTemplatesRoleValues() []string {
	return []string{
		PermissionTemplatesRoleAdmin,
		PermissionTemplatesRoleEmployee,
	}
}

// SchedulesLeaveType is what this field is allowed to be. One of "annual", "unpaid", "sick",
// "unpaid_sick", "maternity", "paternity", "special", "day_off", "compensatory", "personal",
// "emergency", "unexcused_absence".
const (
	SchedulesLeaveTypeAnnual           = "annual"
	SchedulesLeaveTypeUnpaid           = "unpaid"
	SchedulesLeaveTypeSick             = "sick"
	SchedulesLeaveTypeUnpaidSick       = "unpaid_sick"
	SchedulesLeaveTypeMaternity        = "maternity"
	SchedulesLeaveTypePaternity        = "paternity"
	SchedulesLeaveTypeSpecial          = "special"
	SchedulesLeaveTypeDayOff           = "day_off"
	SchedulesLeaveTypeCompensatory     = "compensatory"
	SchedulesLeaveTypePersonal         = "personal"
	SchedulesLeaveTypeEmergency        = "emergency"
	SchedulesLeaveTypeUnexcusedAbsence = "unexcused_absence"
)

// SchedulesLeaveTypeValues is every value of SchedulesLeaveType, in the order the document names
// them.
func SchedulesLeaveTypeValues() []string {
	return []string{
		SchedulesLeaveTypeAnnual,
		SchedulesLeaveTypeUnpaid,
		SchedulesLeaveTypeSick,
		SchedulesLeaveTypeUnpaidSick,
		SchedulesLeaveTypeMaternity,
		SchedulesLeaveTypePaternity,
		SchedulesLeaveTypeSpecial,
		SchedulesLeaveTypeDayOff,
		SchedulesLeaveTypeCompensatory,
		SchedulesLeaveTypePersonal,
		SchedulesLeaveTypeEmergency,
		SchedulesLeaveTypeUnexcusedAbsence,
	}
}

// SchedulesType is what this field is allowed to be. One of "work", "free", "leave".
const (
	SchedulesTypeWork  = "work"
	SchedulesTypeFree  = "free"
	SchedulesTypeLeave = "leave"
)

// SchedulesTypeValues is every value of SchedulesType, in the order the document names them.
func SchedulesTypeValues() []string {
	return []string{
		SchedulesTypeWork,
		SchedulesTypeFree,
		SchedulesTypeLeave,
	}
}

// TasksInclude is what this field is allowed to be. One of "items", "managers", "user", "author".
const (
	TasksIncludeItems    = "items"
	TasksIncludeManagers = "managers"
	TasksIncludeUser     = "user"
	TasksIncludeAuthor   = "author"
)

// TasksIncludeValues is every value of TasksInclude, in the order the document names them.
func TasksIncludeValues() []string {
	return []string{
		TasksIncludeItems,
		TasksIncludeManagers,
		TasksIncludeUser,
		TasksIncludeAuthor,
	}
}

// TasksStatus is what this field is allowed to be. One of "created", "started", "paused",
// "completed", "incompleted", "pastdue".
const (
	TasksStatusCreated     = "created"
	TasksStatusStarted     = "started"
	TasksStatusPaused      = "paused"
	TasksStatusCompleted   = "completed"
	TasksStatusIncompleted = "incompleted"
	TasksStatusPastdue     = "pastdue"
)

// TasksStatusValues is every value of TasksStatus, in the order the document names them.
func TasksStatusValues() []string {
	return []string{
		TasksStatusCreated,
		TasksStatusStarted,
		TasksStatusPaused,
		TasksStatusCompleted,
		TasksStatusIncompleted,
		TasksStatusPastdue,
	}
}

// TimesheetsInclude is what this field is allowed to be. One of "actual", "variance", "user",
// "location", "department", "position".
const (
	TimesheetsIncludeActual     = "actual"
	TimesheetsIncludeVariance   = "variance"
	TimesheetsIncludeUser       = "user"
	TimesheetsIncludeLocation   = "location"
	TimesheetsIncludeDepartment = "department"
	TimesheetsIncludePosition   = "position"
)

// TimesheetsIncludeValues is every value of TimesheetsInclude, in the order the document names
// them.
func TimesheetsIncludeValues() []string {
	return []string{
		TimesheetsIncludeActual,
		TimesheetsIncludeVariance,
		TimesheetsIncludeUser,
		TimesheetsIncludeLocation,
		TimesheetsIncludeDepartment,
		TimesheetsIncludePosition,
	}
}

// UserFiltersInclude is what this field is allowed to be. One of "managers".
const (
	UserFiltersIncludeManagers = "managers"
)

// UserFiltersIncludeValues is every value of UserFiltersInclude, in the order the document names
// them.
func UserFiltersIncludeValues() []string {
	return []string{
		UserFiltersIncludeManagers,
	}
}

// UserRequestsInclude is what this field is allowed to be. One of "content", "user", "author",
// "approvers".
const (
	UserRequestsIncludeContent   = "content"
	UserRequestsIncludeUser      = "user"
	UserRequestsIncludeAuthor    = "author"
	UserRequestsIncludeApprovers = "approvers"
)

// UserRequestsIncludeValues is every value of UserRequestsInclude, in the order the document names
// them.
func UserRequestsIncludeValues() []string {
	return []string{
		UserRequestsIncludeContent,
		UserRequestsIncludeUser,
		UserRequestsIncludeAuthor,
		UserRequestsIncludeApprovers,
	}
}

// UserRequestsLeaveType is what this field is allowed to be. One of "annual", "unpaid", "sick",
// "unpaid_sick", "maternity", "paternity", "special", "partial_day", "day_off", "compensatory",
// "personal", "emergency".
const (
	UserRequestsLeaveTypeAnnual       = "annual"
	UserRequestsLeaveTypeUnpaid       = "unpaid"
	UserRequestsLeaveTypeSick         = "sick"
	UserRequestsLeaveTypeUnpaidSick   = "unpaid_sick"
	UserRequestsLeaveTypeMaternity    = "maternity"
	UserRequestsLeaveTypePaternity    = "paternity"
	UserRequestsLeaveTypeSpecial      = "special"
	UserRequestsLeaveTypePartialDay   = "partial_day"
	UserRequestsLeaveTypeDayOff       = "day_off"
	UserRequestsLeaveTypeCompensatory = "compensatory"
	UserRequestsLeaveTypePersonal     = "personal"
	UserRequestsLeaveTypeEmergency    = "emergency"
)

// UserRequestsLeaveTypeValues is every value of UserRequestsLeaveType, in the order the document
// names them.
func UserRequestsLeaveTypeValues() []string {
	return []string{
		UserRequestsLeaveTypeAnnual,
		UserRequestsLeaveTypeUnpaid,
		UserRequestsLeaveTypeSick,
		UserRequestsLeaveTypeUnpaidSick,
		UserRequestsLeaveTypeMaternity,
		UserRequestsLeaveTypePaternity,
		UserRequestsLeaveTypeSpecial,
		UserRequestsLeaveTypePartialDay,
		UserRequestsLeaveTypeDayOff,
		UserRequestsLeaveTypeCompensatory,
		UserRequestsLeaveTypePersonal,
		UserRequestsLeaveTypeEmergency,
	}
}

// UserRequestsStatus is what this field is allowed to be. One of "pending", "accepted",
// "rejected", "cancelled", "approval", "execution", "signing".
const (
	UserRequestsStatusPending   = "pending"
	UserRequestsStatusAccepted  = "accepted"
	UserRequestsStatusRejected  = "rejected"
	UserRequestsStatusCancelled = "cancelled"
	UserRequestsStatusApproval  = "approval"
	UserRequestsStatusExecution = "execution"
	UserRequestsStatusSigning   = "signing"
)

// UserRequestsStatusValues is every value of UserRequestsStatus, in the order the document names
// them.
func UserRequestsStatusValues() []string {
	return []string{
		UserRequestsStatusPending,
		UserRequestsStatusAccepted,
		UserRequestsStatusRejected,
		UserRequestsStatusCancelled,
		UserRequestsStatusApproval,
		UserRequestsStatusExecution,
		UserRequestsStatusSigning,
	}
}

// UserRequestsType is what this field is allowed to be. One of "leave", "work", "general",
// "finance".
const (
	UserRequestsTypeLeave   = "leave"
	UserRequestsTypeWork    = "work"
	UserRequestsTypeGeneral = "general"
	UserRequestsTypeFinance = "finance"
)

// UserRequestsTypeValues is every value of UserRequestsType, in the order the document names them.
func UserRequestsTypeValues() []string {
	return []string{
		UserRequestsTypeLeave,
		UserRequestsTypeWork,
		UserRequestsTypeGeneral,
		UserRequestsTypeFinance,
	}
}

// UsersEmployment is what this field is allowed to be. One of "full_time", "part_time",
// "irregular_hours", "contract_1", "contract_2", "apprenticeship", "traineeship", "piece_rate",
// "probation", "outstaffing".
const (
	UsersEmploymentFullTime       = "full_time"
	UsersEmploymentPartTime       = "part_time"
	UsersEmploymentIrregularHours = "irregular_hours"
	UsersEmploymentContract1      = "contract_1"
	UsersEmploymentContract2      = "contract_2"
	UsersEmploymentApprenticeship = "apprenticeship"
	UsersEmploymentTraineeship    = "traineeship"
	UsersEmploymentPieceRate      = "piece_rate"
	UsersEmploymentProbation      = "probation"
	UsersEmploymentOutstaffing    = "outstaffing"
)

// UsersEmploymentValues is every value of UsersEmployment, in the order the document names them.
func UsersEmploymentValues() []string {
	return []string{
		UsersEmploymentFullTime,
		UsersEmploymentPartTime,
		UsersEmploymentIrregularHours,
		UsersEmploymentContract1,
		UsersEmploymentContract2,
		UsersEmploymentApprenticeship,
		UsersEmploymentTraineeship,
		UsersEmploymentPieceRate,
		UsersEmploymentProbation,
		UsersEmploymentOutstaffing,
	}
}

// UsersGender is what this field is allowed to be. One of "male", "female", "other".
const (
	UsersGenderMale   = "male"
	UsersGenderFemale = "female"
	UsersGenderOther  = "other"
)

// UsersGenderValues is every value of UsersGender, in the order the document names them.
func UsersGenderValues() []string {
	return []string{
		UsersGenderMale,
		UsersGenderFemale,
		UsersGenderOther,
	}
}

// UsersInclude is what this field is allowed to be. One of "location", "locations", "department",
// "position", "user_filters", "dismissal", "meta", "permission_template", "managed_locations",
// "managed_departments", "managed_user_filters".
const (
	UsersIncludeLocation           = "location"
	UsersIncludeLocations          = "locations"
	UsersIncludeDepartment         = "department"
	UsersIncludePosition           = "position"
	UsersIncludeUserFilters        = "user_filters"
	UsersIncludeDismissal          = "dismissal"
	UsersIncludeMeta               = "meta"
	UsersIncludePermissionTemplate = "permission_template"
	UsersIncludeManagedLocations   = "managed_locations"
	UsersIncludeManagedDepartments = "managed_departments"
	UsersIncludeManagedUserFilters = "managed_user_filters"
)

// UsersIncludeValues is every value of UsersInclude, in the order the document names them.
func UsersIncludeValues() []string {
	return []string{
		UsersIncludeLocation,
		UsersIncludeLocations,
		UsersIncludeDepartment,
		UsersIncludePosition,
		UsersIncludeUserFilters,
		UsersIncludeDismissal,
		UsersIncludeMeta,
		UsersIncludePermissionTemplate,
		UsersIncludeManagedLocations,
		UsersIncludeManagedDepartments,
		UsersIncludeManagedUserFilters,
	}
}

// UsersLocale is what this field is allowed to be. One of "en", "ru", "kk", "uk", "id", "uz",
// "az", "fr", "vi", "zh".
const (
	UsersLocaleEn = "en"
	UsersLocaleRu = "ru"
	UsersLocaleKk = "kk"
	UsersLocaleUk = "uk"
	UsersLocaleID = "id"
	UsersLocaleUz = "uz"
	UsersLocaleAz = "az"
	UsersLocaleFr = "fr"
	UsersLocaleVi = "vi"
	UsersLocaleZh = "zh"
)

// UsersLocaleValues is every value of UsersLocale, in the order the document names them.
func UsersLocaleValues() []string {
	return []string{
		UsersLocaleEn,
		UsersLocaleRu,
		UsersLocaleKk,
		UsersLocaleUk,
		UsersLocaleID,
		UsersLocaleUz,
		UsersLocaleAz,
		UsersLocaleFr,
		UsersLocaleVi,
		UsersLocaleZh,
	}
}

// UsersRole is what this field is allowed to be. One of "admin", "employee".
const (
	UsersRoleAdmin    = "admin"
	UsersRoleEmployee = "employee"
)

// UsersRoleValues is every value of UsersRole, in the order the document names them.
func UsersRoleValues() []string {
	return []string{
		UsersRoleAdmin,
		UsersRoleEmployee,
	}
}

// UsersStatus is what this field is allowed to be. One of "active", "dismissed", "all".
const (
	UsersStatusActive    = "active"
	UsersStatusDismissed = "dismissed"
	UsersStatusAll       = "all"
)

// UsersStatusValues is every value of UsersStatus, in the order the document names them.
func UsersStatusValues() []string {
	return []string{
		UsersStatusActive,
		UsersStatusDismissed,
		UsersStatusAll,
	}
}

// WebhooksDeliveriesInclude is what this field is allowed to be. One of "payload".
const (
	WebhooksDeliveriesIncludePayload = "payload"
)

// WebhooksDeliveriesIncludeValues is every value of WebhooksDeliveriesInclude, in the order the
// document names them.
func WebhooksDeliveriesIncludeValues() []string {
	return []string{
		WebhooksDeliveriesIncludePayload,
	}
}

// WebhooksEvent is one of the values WebhooksEventValues answers, or one the API added after this
// package was built. An alias of string, so any string is one and a switch on it keeps a default
// branch.
type WebhooksEvent = string

// The values of WebhooksEvent the document names: "user.created", "user.updated", "user.deleted",
// "user.restored", "user.purged", "location.created", "location.updated", "location.deleted",
// "department.created", "department.updated", "department.deleted", "position.created",
// "position.updated", "position.deleted", "task.created", "task.completed", "task.approved",
// "task.rejected", "task.reopened", "task.deleted", "checklist.created", "checklist.completed",
// "checklist.approved", "checklist.rejected", "checklist.deleted", "document.signed",
// "document.rejected", "document.revoked", "document.annulled", "payslip.approved",
// "payslip.deleted", "user_request.created", "user_request.approved", "user_request.rejected",
// "user_request.cancelled".
const (
	WebhooksEventUserCreated          = "user.created"
	WebhooksEventUserUpdated          = "user.updated"
	WebhooksEventUserDeleted          = "user.deleted"
	WebhooksEventUserRestored         = "user.restored"
	WebhooksEventUserPurged           = "user.purged"
	WebhooksEventLocationCreated      = "location.created"
	WebhooksEventLocationUpdated      = "location.updated"
	WebhooksEventLocationDeleted      = "location.deleted"
	WebhooksEventDepartmentCreated    = "department.created"
	WebhooksEventDepartmentUpdated    = "department.updated"
	WebhooksEventDepartmentDeleted    = "department.deleted"
	WebhooksEventPositionCreated      = "position.created"
	WebhooksEventPositionUpdated      = "position.updated"
	WebhooksEventPositionDeleted      = "position.deleted"
	WebhooksEventTaskCreated          = "task.created"
	WebhooksEventTaskCompleted        = "task.completed"
	WebhooksEventTaskApproved         = "task.approved"
	WebhooksEventTaskRejected         = "task.rejected"
	WebhooksEventTaskReopened         = "task.reopened"
	WebhooksEventTaskDeleted          = "task.deleted"
	WebhooksEventChecklistCreated     = "checklist.created"
	WebhooksEventChecklistCompleted   = "checklist.completed"
	WebhooksEventChecklistApproved    = "checklist.approved"
	WebhooksEventChecklistRejected    = "checklist.rejected"
	WebhooksEventChecklistDeleted     = "checklist.deleted"
	WebhooksEventDocumentSigned       = "document.signed"
	WebhooksEventDocumentRejected     = "document.rejected"
	WebhooksEventDocumentRevoked      = "document.revoked"
	WebhooksEventDocumentAnnulled     = "document.annulled"
	WebhooksEventPayslipApproved      = "payslip.approved"
	WebhooksEventPayslipDeleted       = "payslip.deleted"
	WebhooksEventUserRequestCreated   = "user_request.created"
	WebhooksEventUserRequestApproved  = "user_request.approved"
	WebhooksEventUserRequestRejected  = "user_request.rejected"
	WebhooksEventUserRequestCancelled = "user_request.cancelled"
)

// WebhooksEventValues is every value of WebhooksEvent, in the order the document names them.
func WebhooksEventValues() []WebhooksEvent {
	return []WebhooksEvent{
		WebhooksEventUserCreated,
		WebhooksEventUserUpdated,
		WebhooksEventUserDeleted,
		WebhooksEventUserRestored,
		WebhooksEventUserPurged,
		WebhooksEventLocationCreated,
		WebhooksEventLocationUpdated,
		WebhooksEventLocationDeleted,
		WebhooksEventDepartmentCreated,
		WebhooksEventDepartmentUpdated,
		WebhooksEventDepartmentDeleted,
		WebhooksEventPositionCreated,
		WebhooksEventPositionUpdated,
		WebhooksEventPositionDeleted,
		WebhooksEventTaskCreated,
		WebhooksEventTaskCompleted,
		WebhooksEventTaskApproved,
		WebhooksEventTaskRejected,
		WebhooksEventTaskReopened,
		WebhooksEventTaskDeleted,
		WebhooksEventChecklistCreated,
		WebhooksEventChecklistCompleted,
		WebhooksEventChecklistApproved,
		WebhooksEventChecklistRejected,
		WebhooksEventChecklistDeleted,
		WebhooksEventDocumentSigned,
		WebhooksEventDocumentRejected,
		WebhooksEventDocumentRevoked,
		WebhooksEventDocumentAnnulled,
		WebhooksEventPayslipApproved,
		WebhooksEventPayslipDeleted,
		WebhooksEventUserRequestCreated,
		WebhooksEventUserRequestApproved,
		WebhooksEventUserRequestRejected,
		WebhooksEventUserRequestCancelled,
	}
}
