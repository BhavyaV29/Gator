package commands
import(
	"github.com/BhavyaV29/Gator/appstate"
	"fmt"
)

//command struct
type Command struct{
	Name string
	Args []string
}

//commands struct to store command names with their funcs
type Commands struct{
	Handlers map[string]func(*appstate.State,Command) error
}

//Run func to execute the func of the particular command
func (c *Commands) Run(s *appstate.State,cmd Command) error{
	handlerFunc,ok:=c.Handlers[cmd.Name]
	if !ok{
		return fmt.Errorf("unknown command: %s",cmd.Name)
	}
	if err:=handlerFunc(s,cmd);err!=nil{
		return fmt.Errorf("run %s: %w",cmd.Name,err)
	}
	return nil
}

//Register func to  register the command on commands
func (c *Commands) Register(name string,f func(*appstate.State,Command)error){
	if c.Handlers==nil{
		c.Handlers=make(map[string]func(*appstate.State,Command) error)
	}
	c.Handlers[name]=f
}



