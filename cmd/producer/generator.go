package main

import (
	"math/rand"
	"time"

	"github.com/cagdasdemirer/lounge/internal/models"
	lorem "github.com/drhodes/golorem"
	"github.com/google/uuid"
)

func RandomLoremText(minWords, maxWords int) string {
	return lorem.Sentence(minWords, maxWords)
}

func RandomInterval(minMs, maxMs int) time.Duration {
	// if maxMs is less than minMs, return regular interval
	if maxMs <= minMs {
		return time.Duration(minMs) * time.Millisecond
	}
	d := rand.Intn(maxMs-minMs+1) + minMs
	return time.Duration(d) * time.Millisecond
}

func CreateRandomComment(minWords, maxWords int) models.Comment {
	return models.Comment{
		CommentID:  uuid.New().String(),
		ChannelID:  models.Channels[rand.Intn(len(models.Channels))],
		CategoryID: models.Categories[rand.Intn(len(models.Categories))],
		Text:       RandomLoremText(minWords, maxWords),
		ReceivedAt: time.Now().In(time.FixedZone("UTC+3", 3*60*60)).Format("2006-01-02T15:04:05.000-0700"),
	}
}
