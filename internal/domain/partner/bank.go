package partner
import "time"

type CompanyBank struct {
	ID int64
	CompanyInformationID int64
	BankName string
	Branch string
	AccountName string
	AccountNumber string
	CityOrCountry string
	Currency string
	SWIFTCode string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}