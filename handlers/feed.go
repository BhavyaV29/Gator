package handlers
 
import(
	"fmt"
	"context"
	"time"
	"github.com/google/uuid"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/BhavyaV29/Gator/appstate"
	"github.com/BhavyaV29/Gator/internal/database"
	"errors"
	"database/sql"
	
	
)

func HandlerAddFeed(s *appstate.State, cmd commands.Command) error{
	if len(cmd.Args)!=2{
		return fmt.Errorf("2 arguments required")
	}
	user,err:=s.Db.GetUserByName(context.Background(),s.Cfg.CurrentUserName)
	if err!=nil{
		if errors.Is(err,sql.ErrNoRows){
			return fmt.Errorf("current user not set")
		}
		return fmt.Errorf("error getting current user:%w",err)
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
	fmt.Printf("%s\n%s\n%s\n%s\n%s\n%s\n",feed.ID,feed.CreatedAt,feed.UpdatedAt,feed.Name,feed.Url,feed.UserID.UUID)
	return nil
}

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