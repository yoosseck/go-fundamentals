package check_errors

import (
	"errors"
	"fmt"
	"log"
	"os"
)

type error interface {
    Error() string
}

type MyError struct {
    Code int
    Msg  string
}

func (e *MyError) Error() string {
    return fmt.Sprintf("Code %d: %s", e.Code, e.Msg)
}

func openFile() {
	f, err := os.Open("filename.ext")
	if err != nil {
		log.Fatal(err)
	}
	// do something with the open *File f
	fmt.Println(f)
}

func mightFail() error {
    return &MyError{Code: 404, Msg: "Not Found"}
}

func main() {
    err := mightFail()
    if err != nil {
        fmt.Println(err) // prints: Code 404: Not Found
    }
}

// Using errors.New and fmt.Errorf
var ErrNotFound = errors.New("resource not found")

func CreateFile(err error) error {
		return fmt.Errorf("read failed: %w", err) // wrap the error	
}


// Custom Error Hierarchies
type ValidationError struct {
    Field string
    Err   error
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %v", e.Field, e.Err)
}

func ValidateName(name string) error {
    if len(name) < 3 {
        return &ValidationError{
            Field: "name",
            Err:   fmt.Errorf("too short"),
        }
    }
    return nil
}