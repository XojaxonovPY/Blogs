package db

import "time"

type RoleType string
type NotificationType string

const (
	Admin  RoleType = "admin"
	Client RoleType = "client"
)

const (
	Liked    NotificationType = "liked"
	Followed NotificationType = "followed"
	Comment  NotificationType = "comment"
	Saved    NotificationType = "saved"
)

type User struct {
	IdColum
	TimeColumns
	FirstName  *string    `gorm:"type:varchar(64)" json:"first_name,omitempty"`
	LastName   *string    `gorm:"type:varchar(64)" json:"last_name,omitempty"`
	Username   string     `gorm:"type:varchar(64);unique;not null" json:"username"`
	Email      string     `gorm:"type:varchar(125);uniqueIndex;not null" json:"email"`
	Password   string     `gorm:"type:varchar(128);not null" json:"password"`
	Bio        *string    `gorm:"type:text"`
	Reputation uint32     `gorm:"default:0"`
	Role       RoleType   `gorm:"type:char(36);index;default:'client'"`
	LastLogin  *time.Time `gorm:"type:timestamp;not null"`
	CityID     *uint      `gorm:"index"`
	City       *City      `gorm:"foreignKey:CityID;constraint:OnDelete:SET NULL"`
	Badges     []*Badge   `gorm:"many2many:user_badges;constraint:OnDelete:CASCADE;"`
}

type City struct {
	IdColum
	Name string `gorm:"unique" json:"name"`
}

func (City) TableName() string {
	return "cities"
}

type Follow struct {
	IdColum
	TimeColumns
	FollowerId  uint  `gorm:"not null;index"`
	Follower    *User `gorm:"foreignKey:FollowerId;constraint:OnDelete:CASCADE"`
	FollowingId uint  `gorm:"not null;index"`
	Following   *User `gorm:"foreignKey:FollowingId;constraint:OnDelete:CASCADE"`
}

type Badge struct {
	IdColum
	Name        string `gorm:"type:varchar(125);not null"`
	Description string `gorm:"type:text"`
	Users       []User `gorm:"many2many:user_badges" json:"users,omitempty"`
}

type Notification struct {
	IdColum
	TimeColumns
	ReceiptID uint             `gorm:"not null" json:"receipt_id"`
	Receipt   *User            `gorm:"foreignKey:ReceiptID;constraint:OnDelete:CASCADE" json:"receipt,omitempty"`
	SenderID  uint             `gorm:"not null" json:"sender_id"`
	Sender    *User            `gorm:"foreignKey:SenderID;constraint:OnDelete:CASCADE" json:"sender,omitempty"`
	Type      NotificationType `gorm:"type:char(36)" json:"notification_type"`
	Message   string           `gorm:"type:varchar(355)" json:"message"`
	IsRead    bool             `gorm:"default:false" json:"is_read"`
}

type Session struct {
	IdColum
	UserId     uint      `gorm:"not null"`
	User       *User     `gorm:"foreignKey:UserId"`
	IPAddress  string    `gorm:"type:varchar(200);not null"`
	DeviceName string    `gorm:"type:varchar(200);not null"`
	LastLogin  time.Time `gorm:"type:timestamp"`
}

type Blog struct {
	IdColum
	TimeColumns
	Title     string      `gorm:"type:varchar(155);not null"`
	Content   string      `gorm:"type:text;not null"`
	Tags      *string     `gorm:"type:char(65)"`
	LikeCount uint        `gorm:"default:0"`
	AuthorId  uint        `gorm:"not null;index"`
	Author    *User       `gorm:"foreignKey:AuthorId;constraint:OnDelete:CASCADE"`
	Images    []BlogImage `gorm:"foreignKey:BlogId"`
	Likes     []Like      `gorm:"foreignKey:BlogId"`
}

type BlogComment struct {
	IdColum
	Content  string `gorm:"type:varchar(500);not null"`
	AuthorId uint   `gorm:"not null"`
	BlogId   uint   `gorm:"not null;index"`
	Author   *User  `gorm:"foreignKey:AuthorId;constraint:OnDelete:CASCADE"`
	Blog     *Blog  `gorm:"foreignKey:BlogId;constraint:OnDelete:CASCADE"`
}

type BlogImage struct {
	IdColum
	TimeColumns
	Url    string `gorm:"type:varchar(355);not null"`
	BlogId uint   `gorm:"not null;index"`
	Blog   *Blog  `gorm:"foreignKey:BlogId;constraint:OnDelete:CASCADE"`
}

type BlogSave struct {
	IdColum
	BlogId uint  `gorm:"not null"`
	UserId uint  `gorm:"not null;uniqueIndex"`
	Blog   *Blog `gorm:"foreignKey:BlogId;constraint:OnDelete:CASCADE"`
	User   *User `gorm:"foreignKey:UserId;constraint:OnDelete:CASCADE"`
}

type Like struct {
	UserId uint  `gorm:"primaryKey"`
	BlogId uint  `gorm:"primaryKey"`
	User   *User `gorm:"foreignKey:UserId;constraint:OnDelete:CASCADE"`
	Blog   *Blog `gorm:"foreignKey:BlogId;constraint:OnDelete:CASCADE"`
}

func (Like) TableName() string {
	return "likes"
}
