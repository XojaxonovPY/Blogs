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
	Email      string     `gorm:"type:varchar(125);unique;not null" json:"email"`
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
	FollowerID  uint  `gorm:"not null;uniqueIndex" json:"follower_id"`
	Follower    *User `gorm:"foreignKey:FollowerID;constraint:OnDelete:CASCADE" json:"follower,omitempty"`
	FollowingID uint  `gorm:"not null;uniqueIndex" json:"following_id"`
	Following   *User `gorm:"foreignKey:FollowingID;constraint:OnDelete:CASCADE" json:"following,omitempty"`
}

type Badge struct {
	IdColum
	Name        string `gorm:"type:varchar(125)"`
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
	UserId     uint      `gorm:"not null" json:"user_id"`
	User       *User     `gorm:"foreignKey:UserId" json:"user,omitempty"`
	IPAddress  string    `gorm:"type:varchar(200)" json:"ip_address"`
	DeviceName string    `gorm:"type:varchar(200)" json:"device_name"`
	LastLogin  time.Time `gorm:"type:timestamp" json:"last_login"`
}
