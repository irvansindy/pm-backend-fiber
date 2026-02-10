package partner
import "time"

type CompanyAttachment struct {
	ID int64
	CompanyInformationID int64
	FileName string
	FilePath string
	FileSize int64
	FileType string
	SortOrder int
	CreatedAt *time.Time
	UpdatedAt *time.Time
}