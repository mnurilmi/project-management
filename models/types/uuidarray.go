package types

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type UUIDArray []uuid.UUID

//Fungsi untuk membaca nilai uuid yang diterima dari database
func (a *UUIDArray) Scan(value interface{}) error{
	var str string
	
	switch v:=value.(type){
	case []byte:
		str = string(v)
	case string:
		str = string(v)
	default:
		return errors.New("failed to parse UUIDArray: unsupport data type")
	}

	str = strings.TrimPrefix(str, "{")
	str = strings.TrimSuffix(str, "}")
	splitedString := strings.Split(str, ",")
	*a = make(UUIDArray,0,len(splitedString))
	for _, v := range splitedString {
		v = strings.TrimSpace(strings.Trim(v, `"`))
		if v == ""{
			continue
		}
		u, err := uuid.Parse(v)
		if err!=nil{
			return fmt.Errorf("invalid UUID in Array: %v", err)
		}
		*a = append(*a, u)
	}
	return nil
}

//Fungsi untuk mengubah format uuid ke format database
func (a UUIDArray)Value()(driver.Value, error){
	if len(a) == 0{
		return "{}", nil
	}
	postgreFormat := make([]string, 0, len(a))
	for _, v := range a {
		postgreFormat = append(postgreFormat, fmt.Sprintf(`"%s"`, v.String()))
	}
	return "{"+strings.Join(postgreFormat, ",")+"}", nil
}

func (UUIDArray)GormDataType()string{
	return "uuid{}"
}