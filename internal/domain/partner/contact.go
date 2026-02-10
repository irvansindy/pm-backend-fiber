package partner
import "time"

type CompanyContact struct {
	ID int64
	CompanyInformationID int64
	Name string
	Department string
	Position string
	Email string
	Phone string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}