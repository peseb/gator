package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/peseb/gator/internal/database"
)

func handlerFeedFollows(s *state, cmd command, currentUser database.User) error {
	feedFollows, err := s.db.GetFeedFollowsByUserID(context.Background(), currentUser.ID)
	if err != nil {
		return err
	}

	fmt.Printf("User %s is following the following feeds:\n", currentUser.Name)
	for _, feedFollow := range feedFollows {
		fmt.Printf("%s\n", feedFollow.FeedName)
	}
	return nil
}

func handlerFeedUnFollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.arguments) < 1 {
		return errors.New("too few arguments")
	}
	url := cmd.arguments[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: currentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Successfullt unfollowed feed %s", feed.Name)
	return nil
}

func handlerFeedFollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.arguments) < 1 {
		return errors.New("too few arguments")
	}
	url := cmd.arguments[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	res, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Created feed follow for user: %s, record: %s\n", res.UserName, res.FeedName)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for i, feed := range feeds {
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("Feed number %v:\n", i)
		fmt.Printf("%s\n", feed.Name)
		fmt.Printf("%s\n", feed.Url)
		fmt.Printf("%s\n\n", user.Name)
	}

	return nil
}

func handlerAddFeed(s *state, cmd command, currentUser database.User) error {
	if len(cmd.arguments) < 2 {
		return errors.New("too few arguments")
	}

	name := cmd.arguments[0]
	url := cmd.arguments[1]
	record, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:       url,
		UserID:    currentUser.ID,
	})
	if err != nil {
		return err
	}
	handlerFeedFollow(s, command{
		arguments: []string{record.Url},
	}, currentUser)
	fmt.Printf("%v\n", record)
	return nil
}

func handlerBrowse(s *state, cmd command, currentUser database.User) error {
	limit := 2
	if len(cmd.arguments) >= 1 {
		userLim, err := strconv.Atoi(cmd.arguments[0])
		if err != nil {
			return err
		}
		limit = userLim
	}

	res, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: currentUser.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}
	for _, post := range res {
		fmt.Printf("%v: \n", post.Title)
		fmt.Printf("%v: \n", post.Description)
	}
	return nil
}

func handlerRss(s *state, cmd command) error {
	if len(cmd.arguments) < 1 {
		return errors.New("too few arguments")
	}
	time_between_reqs := cmd.arguments[0]
	timeBetweenRequests, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID: nextFeed.ID,
		LastFetchedAt: sql.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		},
		UpdatedAt: time.Now().UTC(),
	})

	fmt.Printf("Fetching feed: %v\n", nextFeed.Name)
	feed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	for _, item := range feed.Channel.Item {
		timeStr := "Sun, 14 Sep 2025 05:42:38"
		publishedDate, _ := time.Parse(timeStr, item.PubDate)
		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: publishedDate,
			FeedID:      nextFeed.ID,
		})

		if err != nil {
			if !strings.Contains(err.Error(), "duplicate key value violates unique constraint \"posts_url_key\"") {
				fmt.Printf("Error when saving post to db: %v", err)
			}
		}
	}
	return nil
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var rss *RSSFeed
	err = xml.Unmarshal(bytes, &rss)
	if err != nil {
		return nil, err
	}

	rss.Channel.Description = html.UnescapeString(rss.Channel.Description)
	rss.Channel.Title = html.UnescapeString(rss.Channel.Title)
	for i := 0; i < len(rss.Channel.Item); i++ {
		item := rss.Channel.Item[i]
		item.Description = html.UnescapeString(item.Description)
		item.Title = html.UnescapeString(item.Title)
		rss.Channel.Item[i] = item
	}
	return rss, nil
}
