package main

import (
	"fmt"

	. "github.com/go-extreme/di-container/v2.1"
)

func TestInjection() {

	config := DefaultContainerConfig()

	c := NewContainerWithConfig(config)

	type User struct {
		Name string
		Age  int
	}

	u := &User{Name: "John", Age: 30}
	c.RegisterSingleton((*User)(nil), u)

	type UserKey struct {
		user *User `inject:"true" `
	}

	k := &UserKey{}
	c.RegisterSingleton((*UserKey)(nil), k)

	resolve, err := c.Resolve((*UserKey)(nil))
	if err != nil {
		return
	}

	fmt.Println(resolve.(*UserKey).user)

	c.PrettyPrint()
}

func main() {
	TestInjection()
}
