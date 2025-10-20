package models

type ProductSize struct {
	Value         string  `json:"value" bson:"value"`
	Label         string  `json:"label" bson:"label"`
	Price         float64 `json:"price" bson:"price"`
	OriginalPrice float64 `json:"originalPrice,omitempty" bson:"originalPrice,omitempty"`
	InStock       bool    `json:"inStock" bson:"inStock"`
}

type ProductFAQ struct {
	Question string `json:"question" bson:"question"`
	Answer   string `json:"answer" bson:"answer"`
}

type ProductMedia struct {
	Type    string   `json:"type" bson:"type"` // "image", "images", or "video"
	Sources []string `json:"sources" bson:"sources"`
}

type Product struct {
	ID               string        `json:"id,omitempty" bson:"_id,omitempty"`
	Slug             string        `json:"slug" bson:"slug"`
	Name             string        `json:"name" bson:"name"`
	Description      string        `json:"description" bson:"description"`
	ShortDescription string        `json:"shortDescription,omitempty" bson:"shortDescription,omitempty"`
	Price            float64       `json:"price" bson:"price"`
	OriginalPrice    float64       `json:"originalPrice,omitempty" bson:"originalPrice,omitempty"`
	Media            ProductMedia  `json:"media" bson:"media"`
	Category         string        `json:"category" bson:"category"`
	Featured         bool          `json:"featured,omitempty" bson:"featured,omitempty"`
	Tags             []string      `json:"tags,omitempty" bson:"tags,omitempty"`
	New              bool          `json:"new,omitempty" bson:"new,omitempty"`
	BestSeller       bool          `json:"bestSeller,omitempty" bson:"bestSeller,omitempty"`
	Sizes            []ProductSize `json:"sizes,omitempty" bson:"sizes,omitempty"`
	Ingredients      []string      `json:"ingredients,omitempty" bson:"ingredients,omitempty"`
	FAQs             []ProductFAQ  `json:"faqs,omitempty" bson:"faqs,omitempty"`
}
