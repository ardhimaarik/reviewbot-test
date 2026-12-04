package user

import "fmt"

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

type Service struct {
	users map[int]*User
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetUser(id int) *User {
	return s.users[id]
}

func (s *Service) CreateUser(name, email string, age int) *User {
	id := len(s.users) + 1
	user := &User{ID: id, Name: name, Email: email, Age: age}
	s.users[id] = user
	return user
}

func (s *Service) DeleteUser(id int) error {
	if s.users[id] == nil {
		return fmt.Errorf("user not found")
	}
	delete(s.users, id)
	return nil
}
