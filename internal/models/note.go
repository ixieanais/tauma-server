package models

type Note struct {
	BaseModel
	Name    string `gorm:"not null;index:idx_note_folder_name,unique"`
	Content *string
}
