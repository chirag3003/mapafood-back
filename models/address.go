package models

type Address struct {
	ID            string `json:"id,omitempty" bson:"_id,omitempty"`
	UserID        string `json:"userId" bson:"userId"`
	Name          string `json:"name" bson:"name"`
	ContactNumber string `json:"contactNumber" bson:"contactNumber"`
	AddressLine1  string `json:"addressLine1" bson:"addressLine1"`
	AddressLine2  string `json:"addressLine2,omitempty" bson:"addressLine2,omitempty"`
	City          string `json:"city" bson:"city"`
	State         string `json:"state" bson:"state"`
	ZipCode       string `json:"zipCode" bson:"zipCode"`
	IsDefault     bool   `json:"isDefault" bson:"isDefault"`
}
