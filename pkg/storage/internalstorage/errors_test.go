package internalstorage

import (
	"testing"

	"github.com/go-sql-driver/mysql"

	"github.com/clusterpedia-io/clusterpedia/pkg/storage"
)

func TestInterpretMysqlRecoverableErrors(t *testing.T) {
	cfg := &Config{MySQL: &MySQLConfig{RecoverableErrNumbers: []int{1158}}}
	cfg.addMysqlErrorNumbers()

	for _, number := range []uint16{1053, 1205, 1290, 1158} {
		err := InterpretDBError("test", &mysql.MySQLError{Number: number})
		if !storage.IsRecoverableException(err) {
			t.Errorf("expected error %d to be recoverable, got %v", number, err)
		}
	}
}
