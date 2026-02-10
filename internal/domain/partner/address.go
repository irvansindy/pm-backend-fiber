package partner
import "time"

type CompanyAddress struct {
	ID int64
	CompanyInformationID int64
	Address string
	Country string
	StateProvince int
	City int
	PostalCode string
	PhoneNumber string
	FaxNumber string
	Latitude string
	Longitude string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}