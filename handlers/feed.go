package handlers
 
import(
	"fmt"
	"context"
	"time"
	"github.com/google/uuid"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/BhavyaV29/Gator/appstate"
	"github.com/BhavyaV29/Gator/internal/database"
	
	
	
)

//func to add feed

func HandlerAddFeed(s *appstate.State, cmd commands.Command, user database.User) error{
	if len(cmd.Args)!=2{
		return fmt.Errorf("2 arguments required")
	}

	feedParams:=database.CreateFeedParams{
		ID:uuid.New(),
		CreatedAt:time.Now(),
		UpdatedAt:time.Now(),
		Name:cmd.Args[0],
		Url:cmd.Args[1],
		UserID:uuid.NullUUID{UUID:user.ID, Valid: true},
	}
	feed,err:=s.Db.CreateFeed(context.Background(),feedParams)
	if err!=nil{
		return fmt.Errorf("error creating feed: %w",err)
	}
	//making the current user follow the feed
	followParams:=database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:uuid.NullUUID{UUID:user.ID, Valid: true},
		FeedID:uuid.NullUUID{UUID:feed.ID,Valid:true},
	}
	_,err=s.Db.CreateFeedFollow(context.Background(),followParams)
	if err!=nil{
		return fmt.Errorf("error creating feed follow: %w",err)
	}

	fmt.Printf("%s\n%s\n%s\n%s\n%s\n%s\n",feed.ID,feed.CreatedAt,feed.UpdatedAt,feed.Name,feed.Url,feed.UserID.UUID)
	return nil
}
//func to print feeds added by current user
func HandlerFeeds(s *appstate.State, cmd commands.Command) error{
	feeds,err:=s.Db.GetFeeds(context.Background())
	if err!=nil{
		return fmt.Errorf("error getting feeds: %w",err)
	}
	for _,feed := range feeds{
		fmt.Printf("Name: %s \n URL: %s \n Username: %s\n",feed.Name,feed.UserName,feed.Url)
	}
	return nil

}

//func to follow feed by current user
func HandlerFollowFeed(s *appstate.State, cmd commands.Command,user database.User) error{
	if len(cmd.Args)!=1{
		return fmt.Errorf("one url argument required")
	}
	
	feed,err:=s.Db.GetFeedByURL(context.Background(),cmd.Args[0])
	if err!=nil{
		return fmt.Errorf("error getting feed by URL: %w",err)
	}

	feedParams:=database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:uuid.NullUUID{UUID:user.ID,Valid:true},
		FeedID:uuid.NullUUID{UUID:feed.ID,Valid:true},
	}
	feedFollow,err:=s.Db.CreateFeedFollow(context.Background(),feedParams)
	if err!=nil{
		return fmt.Errorf("error creating feed follow: %w",err)
	}
	fmt.Printf("Feed name: %s \n UserName: %s \n", feedFollow.FeedName,feedFollow.UserName)
	return nil
}

//func to print feed names of current user
func HandlerFollowing(s *appstate.State,cmd commands.Command,user database.User) error{
	if len(cmd.Args) !=0{
		return fmt.Errorf("no arguments required")
	}
	
	feedFollows,err:=s.Db.GetFeedFollowsForUser(context.Background(),uuid.NullUUID{UUID:user.ID,Valid:true})
	if err!=nil{
		return fmt.Errorf("error getting followed feeds: %w",err)
	}
	for _,feed := range feedFollows{
		fmt.Printf("%s\n",feed.FeedName)
	}
	return nil
}

//handler to unfollow feed by current user
func HandlerUnfollow(s *appstate.State, cmd commands.Command, user database.User) error{
	if len(cmd.Args)!=1{
		return fmt.Errorf("only one url argument required")
	}
	feed,err:=s.Db.GetFeedByURL(context.Background(),cmd.Args[0])
	if err!=nil{
		return fmt.Errorf("error getting feed by url: %w",err)
	}
	deleteFeedParams:=database.DeleteFeedFollowParams{
		UserID: uuid.NullUUID{UUID:user.ID,Valid:true},
		FeedID: uuid.NullUUID{UUID:feed.ID,Valid:true},
	}

	numAffected,err:=s.Db.DeleteFeedFollow(context.Background(),deleteFeedParams)
	if err!=nil{
		return fmt.Errorf("error deleting feed follow: %w",err)
	}
	if numAffected==0{
		fmt.Printf("nothing to unfollow")
	}
	return nil
}