package partner
import "time"

type CompanyLiablePerson struct {
	ID int64
	CompanyInformationID int64
	Name string
	Position string
	Email string
	Phone string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}