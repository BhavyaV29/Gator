package handlers
import(
	"time"
	"log"
	"fmt"
	"context"
	"errors"
	"database/sql"
	"github.com/BhavyaV29/Gator/appstate"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/lib/pq"
	"github.com/google/uuid"
	"github.com/BhavyaV29/Gator/internal/database"

)
//func to detect unique violation
func isUniqueViolation(err error) bool{
	var pqError *pq.Error
	return errors.As(err,&pqError) && pqError.Code=="23505"
}
//func to reset db
func HandlerReset(s *appstate.State,cmd commands.Command)error{
	err:=s.Db.DeleteUsers(context.Background())
	if err!=nil{
		return fmt.Errorf("db reset successfully")
	}
	return nil
}
//func for login command
func HandlerLogin(s *appstate.State,cmd commands.Command) error{
	
	if len(cmd.Args)!=1{
		return fmt.Errorf("one username argument required")
	}
	_,err:=s.Db.GetUserByName(context.Background(),cmd.Args[0])
	if err!=nil{
		if errors.Is(err,sql.ErrNoRows){
			return fmt.Errorf("Username does not exist, register first")
		}
		return fmt.Errorf("db error: %w", err)
	}

	if err:=s.Cfg.SetUser(cmd.Args[0]);err!=nil{
		return fmt.Errorf("Set user: %w",err)
	}
	
	fmt.Printf("user has been set: %s\n",cmd.Args[0])
	return nil
}


//func to Register User
func HandlerRegister(s *appstate.State,cmd commands.Command) error{
	if len(cmd.Args)!=1{
		return fmt.Errorf("one username argument required")
	}
	params:=database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt:time.Now(),
		Name: cmd.Args[0],
	}
	user,err:=s.Db.CreateUser(context.Background(),params)
	if err!=nil{
		if isUniqueViolation(err){
			return fmt.Errorf("user already exists")
		}
		return fmt.Errorf("Create User: %w",err)
	}
	if err=s.Cfg.SetUser(user.Name);err!=nil{
		return fmt.Errorf("set user: %w",err)
	}
	fmt.Printf("user %q was created.\n",user.Name)
	log.Printf("created user: %+v\n",user)


	return nil

}

//func to get all users
func HandlerUsers(s *appstate.State, cmd commands.Command) error{
	users,err:=s.Db.GetUsers(context.Background())
	if err!=nil{
		return fmt.Errorf("get users error: %w", err)
	}
	for _,user:=range users{
		if user==s.Cfg.CurrentUserName{
			fmt.Printf("* %s (current)\n",user)
		}else{
			fmt.Printf("* %s\n",user)
		}
	}
	return nil
}

