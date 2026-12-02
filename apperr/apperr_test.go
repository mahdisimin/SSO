package apperr

import (
	"fmt"
	"testing"
)

func TestKindOf(t *testing.T) {
	kind := KindOf(nil)
	fmt.Println(kind)
}
