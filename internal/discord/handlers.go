package discord

import (
	"context"
	"log"
	"strings"
	"time"
	"video-pipeline/internal/queue"

	"github.com/google/uuid"

	"github.com/bwmarrin/discordgo"
)

<<<<<<< HEAD
const timeout = time.Second * 10
=======
const retryLimit = 2
const timeLimit = 10
>>>>>>> 1ac47f3b4c025ef2214c77ee6ca135c2562ddbeb

func (b *Bot) handleMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {

	// ignore messages sent by bots
	if m.Author.Bot {
		return
	}

	// checking attachments for file extensions
	for _, attachment := range m.Attachments {
		b.queueAttachment(s, m, attachment)
	}

}

func (b *Bot) queueAttachment(s *discordgo.Session, m *discordgo.MessageCreate, attachment *discordgo.MessageAttachment) {
	if strings.HasSuffix(strings.ToLower(attachment.Filename), ".mp4") {
		// video attachment found! create job to be published

		job := queue.VideoJob{
			JobId:          uuid.New(),
			ChannelId:      m.ChannelID,
			MessageId:      m.ID,
			UserId:         m.Author.ID,
			VideoURL:       attachment.URL,
			Filename:       attachment.Filename,
			JobRequestedAt: time.Now().UTC(),
		}

<<<<<<< HEAD
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
=======
		ctx, cancel := context.WithTimeout(context.Background(), timeLimit*time.Second)
>>>>>>> 1ac47f3b4c025ef2214c77ee6ca135c2562ddbeb
		defer cancel()

		for range retryLimit {
			err := b.publisher.PublishVideoJob(ctx, job)
			if err != nil {
				log.Printf("[Gateway] Failed to publish job: %v", err)
			} else {
				_, _ = s.ChannelMessageSend(m.ChannelID, "✅ Video successfully queued for transcoding!")
				return
			}
		}
		_, _ = s.ChannelMessageSend(m.ChannelID, "❌ Failed to queue video for processing. Check file to verify")
	}
}
