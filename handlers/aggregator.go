package handlers
import(
	"fmt"
	"context"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/BhavyaV29/Gator/internal/rss"
	"github.com/BhavyaV29/Gator/appstate"
	"github.com/BhavyaV29/Gator/internal/database"
	"time"
	"github.com/google/uuid"
	"database/sql"
)



func HandlerAgg(s *appstate.State, cmd commands.Command) error{
	if len(cmd.Args)!=1{
		return fmt.Errorf("usage: %v <time_between_requests>",cmd.Name)
	}

	timeBetweenRequests,err:=time.ParseDuration(cmd.Args[0])
	if err!=nil{
		return fmt.Errorf("invalid duration: %w",err)
	}
	
	fmt.Printf("Collecting feeds every %s...\n",timeBetweenRequests)
	
	if err=scrapeFeeds(s);err!=nil{
		return fmt.Errorf("scrape feed: %w",err)
	}
	
	ticker:=time.NewTicker(timeBetweenRequests)
	for ;; <-ticker.C{
		if err=scrapeFeeds(s);err!=nil{
			fmt.Printf("scrape feed: %v\n",err)
			continue
		}
	}
	return nil
	
}



func scrapeFeeds(s *appstate.State)error{
	feed,err:=s.Db.GetNextFeedToFetch(context.Background())
	if err!=nil{
		return fmt.Errorf("get next feed: %w",err)
	}

	if err=scrapeFeed(s.Db,feed);err!=nil{
		return fmt.Errorf("scrape feed %s: %w",feed.Url,err)
	}
	return nil
}

func scrapeFeed(db *database.Queries,feed database.Feed) error {
	err:=db.MarkFeedFetched(context.Background(),feed.ID)
	if err!=nil{
		return fmt.Errorf("mark fetched: %w",err)
	}
	scrapedFeed,err:=rss.FetchFeed(context.Background(),feed.Url)
	if err!=nil{
		return fmt.Errorf("fetch feed: %w",err)
	}

	for _,item := range scrapedFeed.Channel.Item{

		pubTime,err:=time.Parse(time.RFC1123Z,item.PubDate)
		if err!=nil{
			fmt.Printf("bad pubDate %q: %v\n",item.PubDate,err)
			pubTime=time.Time{}
		}
		
		postParams:=database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt:time.Now(),
			Title: item.Title,
			Url: item.Link,
			Description: sql.NullString{String:item.Description,Valid:true,},
			PublishedAt: pubTime,
			FeedID: feed.ID,
		}
		_,err=db.CreatePost(context.Background(),postParams)
		if err!=nil{
			if isUniqueViolation(err){
				continue				
			} else {
				fmt.Printf("error creating post: %v\n",err)
			}
		}
	}
	return nil
}