package handlers
import(
	
	"fmt"
	"context"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/BhavyaV29/Gator/internal/rss"
	"github.com/BhavyaV29/Gator/appstate"

)

func HandlerAgg(s *appstate.State, cmd commands.Command) error{
	if len(cmd.Args)!=0{
		return fmt.Errorf("no additional arguments required")
	}
	feed,err:=rss.FetchFeed(context.Background(),"https://www.wagslane.dev/index.xml")
	if err!=nil{
		return fmt.Errorf("fetching feed failed")
	}
	fmt.Printf("%+v",*feed)
	return nil

}