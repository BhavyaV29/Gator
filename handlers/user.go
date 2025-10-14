package handlers
import(
	"github.com/BhavyaV29/Gator/appstate"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"fmt"

)

//func for login command
func HandlerLogin(s *appstate.State,cmd commands.Command) error{
	
	if len(cmd.Args)!=1{
		return fmt.Errorf("one username argument required")
	}
	if err:=s.Cfg.SetUser(cmd.Args[0]);err!=nil{
		return fmt.Errorf("Set user: %w",err)
	}
	
	fmt.Printf("user has been set: %s\n",cmd.Args[0])
	return nil
}

