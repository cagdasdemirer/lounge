package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChannel_String(t *testing.T) {
	tests := []struct {
		name     string
		channel  Channel
		expected string
	}{
		{
			name:     "Facebook channel",
			channel:  ChannelFacebook,
			expected: "facebook",
		},
		{
			name:     "Google Maps channel",
			channel:  ChannelGoogleMaps,
			expected: "google_maps",
		},
		{
			name:     "Yelp channel",
			channel:  ChannelYelp,
			expected: "yelp",
		},
		{
			name:     "TripAdvisor channel",
			channel:  ChannelTripAdvisor,
			expected: "trip_advisor",
		},
		{
			name:     "Zomato channel",
			channel:  ChannelZomato,
			expected: "zomato",
		},
		{
			name:     "Foursquare channel",
			channel:  ChannelFoursquare,
			expected: "foursquare",
		},
		{
			name:     "Unknown channel",
			channel:  Channel(999),
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.channel.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCategory_String(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		expected string
	}{
		{
			name:     "Taste category",
			category: CategoryTaste,
			expected: "taste",
		},
		{
			name:     "Service category",
			category: CategoryService,
			expected: "service",
		},
		{
			name:     "Ambiance category",
			category: CategoryAmbiance,
			expected: "ambiance",
		},
		{
			name:     "Hygiene category",
			category: CategoryHygiene,
			expected: "hygiene",
		},
		{
			name:     "Variety category",
			category: CategoryVariety,
			expected: "variety",
		},
		{
			name:     "Price category",
			category: CategoryPrice,
			expected: "price",
		},
		{
			name:     "Unknown category",
			category: Category(999),
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.category.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestChannel_FromString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Channel
		valid    bool
	}{
		{
			name:     "Valid facebook channel",
			input:    "facebook",
			expected: ChannelFacebook,
			valid:    true,
		},
		{
			name:     "Valid google_maps channel",
			input:    "google_maps",
			expected: ChannelGoogleMaps,
			valid:    true,
		},
		{
			name:     "Valid yelp channel",
			input:    "yelp",
			expected: ChannelYelp,
			valid:    true,
		},
		{
			name:     "Valid trip_advisor channel",
			input:    "trip_advisor",
			expected: ChannelTripAdvisor,
			valid:    true,
		},
		{
			name:     "Valid zomato channel",
			input:    "zomato",
			expected: ChannelZomato,
			valid:    true,
		},
		{
			name:     "Valid foursquare channel",
			input:    "foursquare",
			expected: ChannelFoursquare,
			valid:    true,
		},
		{
			name:     "Invalid channel",
			input:    "invalid",
			expected: Channel(0),
			valid:    false,
		},
		{
			name:     "Empty channel",
			input:    "",
			expected: Channel(0),
			valid:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ChannelFromString(tt.input)
			if tt.valid {
				assert.Equal(t, tt.expected, result)
			} else {
				assert.Equal(t, Channel(0), result)
			}
		})
	}
}

func TestCategory_FromString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Category
		valid    bool
	}{
		{
			name:     "Valid taste category",
			input:    "taste",
			expected: CategoryTaste,
			valid:    true,
		},
		{
			name:     "Valid service category",
			input:    "service",
			expected: CategoryService,
			valid:    true,
		},
		{
			name:     "Valid ambiance category",
			input:    "ambiance",
			expected: CategoryAmbiance,
			valid:    true,
		},
		{
			name:     "Valid hygiene category",
			input:    "hygiene",
			expected: CategoryHygiene,
			valid:    true,
		},
		{
			name:     "Valid variety category",
			input:    "variety",
			expected: CategoryVariety,
			valid:    true,
		},
		{
			name:     "Valid price category",
			input:    "price",
			expected: CategoryPrice,
			valid:    true,
		},
		{
			name:     "Invalid category",
			input:    "invalid",
			expected: Category(0),
			valid:    false,
		},
		{
			name:     "Empty category",
			input:    "",
			expected: Category(0),
			valid:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CategoryFromString(tt.input)
			if tt.valid {
				assert.Equal(t, tt.expected, result)
			} else {
				assert.Equal(t, Category(0), result)
			}
		})
	}
}

func TestComment_Validation(t *testing.T) {
	tests := []struct {
		name    string
		comment Comment
		valid   bool
	}{
		{
			name: "Valid comment",
			comment: Comment{
				CommentID:  "test-id-123",
				ChannelID:  ChannelFacebook,
				CategoryID: CategoryTaste,
				Text:       "This is a test comment",
				ReceivedAt: "2023-01-01T12:00:00.000+03:00",
			},
			valid: true,
		},
		{
			name: "Empty comment ID",
			comment: Comment{
				CommentID:  "",
				ChannelID:  ChannelFacebook,
				CategoryID: CategoryTaste,
				Text:       "This is a test comment",
				ReceivedAt: "2023-01-01T12:00:00.000+03:00",
			},
			valid: false,
		},
		{
			name: "Empty text",
			comment: Comment{
				CommentID:  "test-id-123",
				ChannelID:  ChannelFacebook,
				CategoryID: CategoryTaste,
				Text:       "",
				ReceivedAt: "2023-01-01T12:00:00.000+03:00",
			},
			valid: false,
		},
		{
			name: "Empty received at",
			comment: Comment{
				CommentID:  "test-id-123",
				ChannelID:  ChannelFacebook,
				CategoryID: CategoryTaste,
				Text:       "This is a test comment",
				ReceivedAt: "",
			},
			valid: false,
		},
		{
			name: "Invalid channel ID",
			comment: Comment{
				CommentID:  "test-id-123",
				ChannelID:  Channel(999),
				CategoryID: CategoryTaste,
				Text:       "This is a test comment",
				ReceivedAt: "2023-01-01T12:00:00.000+03:00",
			},
			valid: false,
		},
		{
			name: "Invalid category ID",
			comment: Comment{
				CommentID:  "test-id-123",
				ChannelID:  ChannelFacebook,
				CategoryID: Category(999),
				Text:       "This is a test comment",
				ReceivedAt: "2023-01-01T12:00:00.000+03:00",
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.comment.IsValid()
			assert.Equal(t, tt.valid, result)
		})
	}
}

func TestChannel_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		channel  Channel
		expected bool
	}{
		{
			name:     "Valid Facebook channel",
			channel:  ChannelFacebook,
			expected: true,
		},
		{
			name:     "Valid Google Maps channel",
			channel:  ChannelGoogleMaps,
			expected: true,
		},
		{
			name:     "Valid Yelp channel",
			channel:  ChannelYelp,
			expected: true,
		},
		{
			name:     "Valid TripAdvisor channel",
			channel:  ChannelTripAdvisor,
			expected: true,
		},
		{
			name:     "Valid Zomato channel",
			channel:  ChannelZomato,
			expected: true,
		},
		{
			name:     "Valid Foursquare channel",
			channel:  ChannelFoursquare,
			expected: true,
		},
		{
			name:     "Invalid channel",
			channel:  Channel(999),
			expected: false,
		},
		{
			name:     "Zero channel",
			channel:  Channel(0),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.channel.IsValid()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCategory_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		expected bool
	}{
		{
			name:     "Valid Taste category",
			category: CategoryTaste,
			expected: true,
		},
		{
			name:     "Valid Service category",
			category: CategoryService,
			expected: true,
		},
		{
			name:     "Valid Ambiance category",
			category: CategoryAmbiance,
			expected: true,
		},
		{
			name:     "Valid Hygiene category",
			category: CategoryHygiene,
			expected: true,
		},
		{
			name:     "Valid Variety category",
			category: CategoryVariety,
			expected: true,
		},
		{
			name:     "Valid Price category",
			category: CategoryPrice,
			expected: true,
		},
		{
			name:     "Invalid category",
			category: Category(999),
			expected: false,
		},
		{
			name:     "Zero category",
			category: Category(0),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.category.IsValid()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestChannels_Slice(t *testing.T) {
	// Test that all channels are valid
	for _, channel := range Channels {
		assert.True(t, channel.IsValid(), "Channel %d should be valid", channel)
	}

	// Test that we have all expected channels
	expectedChannels := []Channel{
		ChannelFacebook, ChannelGoogleMaps, ChannelYelp,
		ChannelTripAdvisor, ChannelZomato, ChannelFoursquare,
	}
	assert.ElementsMatch(t, expectedChannels, Channels)
}

func TestCategories_Slice(t *testing.T) {
	// Test that all categories are valid
	for _, category := range Categories {
		assert.True(t, category.IsValid(), "Category %d should be valid", category)
	}

	// Test that we have all expected categories
	expectedCategories := []Category{
		CategoryTaste, CategoryService, CategoryAmbiance,
		CategoryHygiene, CategoryVariety, CategoryPrice,
	}
	assert.ElementsMatch(t, expectedCategories, Categories)
}

func TestChannelMap_Completeness(t *testing.T) {
	// Test that all channels have string mappings
	for _, channel := range Channels {
		_, exists := ChannelMap[channel]
		assert.True(t, exists, "Channel %d should have string mapping", channel)
	}

	// Test that all mappings are correct
	for channel, str := range ChannelMap {
		assert.Equal(t, str, channel.String(), "Channel %d string mapping should match String() method", channel)
	}
}

func TestCategoryMap_Completeness(t *testing.T) {
	// Test that all categories have string mappings
	for _, category := range Categories {
		_, exists := CategoryMap[category]
		assert.True(t, exists, "Category %d should have string mapping", category)
	}

	// Test that all mappings are correct
	for category, str := range CategoryMap {
		assert.Equal(t, str, category.String(), "Category %d string mapping should match String() method", category)
	}
}
