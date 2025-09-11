package models

type Channel int

const (
	ChannelFacebook    Channel = 1
	ChannelGoogleMaps  Channel = 2
	ChannelYelp        Channel = 3
	ChannelTripAdvisor Channel = 4
	ChannelZomato      Channel = 5
	ChannelFoursquare  Channel = 6
)

type Category int

const (
	CategoryTaste    Category = 1
	CategoryService  Category = 2
	CategoryAmbiance Category = 3
	CategoryHygiene  Category = 4
	CategoryVariety  Category = 5
	CategoryPrice    Category = 6
)

// Slices for fast random selection
var Channels = []Channel{
	ChannelFacebook,
	ChannelGoogleMaps,
	ChannelYelp,
	ChannelTripAdvisor,
	ChannelZomato,
	ChannelFoursquare,
}

var Categories = []Category{
	CategoryTaste,
	CategoryService,
	CategoryAmbiance,
	CategoryHygiene,
	CategoryVariety,
	CategoryPrice,
}

// Maps for string conversion
var ChannelMap = map[Channel]string{
	ChannelFacebook:    "facebook",
	ChannelGoogleMaps:  "google_maps",
	ChannelYelp:        "yelp",
	ChannelTripAdvisor: "trip_advisor",
	ChannelZomato:      "zomato",
	ChannelFoursquare:  "foursquare",
}
var CategoryMap = map[Category]string{
	CategoryTaste:    "taste",
	CategoryService:  "service",
	CategoryAmbiance: "ambiance",
	CategoryHygiene:  "hygiene",
	CategoryVariety:  "variety",
	CategoryPrice:    "price",
}

type Comment struct {
	CommentID  string   `json:"commentId" bson:"comment_id"`
	ChannelID  Channel  `json:"channelId" bson:"channel_id"`
	CategoryID Category `json:"categoryId" bson:"category_id"`
	Text       string   `json:"text" bson:"text"`
	ReceivedAt string   `json:"receivedAt" bson:"received_at"`
}

// String returns the string representation of the channel
func (c Channel) String() string {
	if str, exists := ChannelMap[c]; exists {
		return str
	}
	return ""
}

// String returns the string representation of the category
func (c Category) String() string {
	if str, exists := CategoryMap[c]; exists {
		return str
	}
	return ""
}

// IsValid checks if the channel is valid
func (c Channel) IsValid() bool {
	_, exists := ChannelMap[c]
	return exists
}

// IsValid checks if the category is valid
func (c Category) IsValid() bool {
	_, exists := CategoryMap[c]
	return exists
}

// ChannelFromString converts a string to a Channel
func ChannelFromString(s string) Channel {
	for channel, str := range ChannelMap {
		if str == s {
			return channel
		}
	}
	return Channel(0)
}

// CategoryFromString converts a string to a Category
func CategoryFromString(s string) Category {
	for category, str := range CategoryMap {
		if str == s {
			return category
		}
	}
	return Category(0)
}

// IsValid validates the comment
func (c Comment) IsValid() bool {
	return c.CommentID != "" &&
		c.Text != "" &&
		c.ReceivedAt != "" &&
		c.ChannelID.IsValid() &&
		c.CategoryID.IsValid()
}
