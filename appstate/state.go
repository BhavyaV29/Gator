package appstate
import (
	"github.com/BhavyaV29/Gator/internal/config"
	"github.com/BhavyaV29/Gator/internal/database"
)

type State struct{
	Cfg *config.Config
	Db *database.Queries
}