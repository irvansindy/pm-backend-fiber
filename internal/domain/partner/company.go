package partner
import "time"

type CompanyInformation struct {
	ID int64
	FormLinkID int64
	UserID int64
	CompanyName string
	GroupName string
	Type string
	EstablishedYear int
	TotalEmployees int
	OwnerName string
	Npwp string
	BusinessClassification string
	BusinessClassificationDetail string
	OtherBusinessClassification string
	WebsiteAddress string
	SystemManagement string
	ContactPerson string
	CommunicationLanguage string
	EmailAddress string
	TermOfPayment string
	CreditLimit float64
	SupplierNumber string
	Status string
	OfficeID int64
	DepartmentID int64
	Blacklist bool
	CreatedAt *time.Time
	UpdatedAt *time.Time
}