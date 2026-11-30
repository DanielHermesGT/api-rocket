package User

import "github.com/google/uuid"

type Application struct {
	data map[uuid.UUID]UserSchema
}

func NewApplication() *Application {
	return &Application{
		data: make(map[uuid.UUID]UserSchema),
	}
}

type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

func (a *Application) FindAll() []User {
	users := make([]User, 0, len(a.data))
	for id, u := range a.data {
		users = append(users, User{
			ID:        id,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Biography: u.Biography,
		})
	}
	return users
}

func (a *Application) FindById(id uuid.UUID) *User {
	u, ok := a.data[id]
	if !ok {
		return nil
	}
	return &User{
		ID:        id,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Biography: u.Biography,
	}
}

func (a *Application) Insert(newUser UserSchema) User {
	id := uuid.New()
	a.data[id] = newUser
	return User{
		ID:        id,
		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Biography: newUser.Biography,
	}
}

func (a *Application) Update(id uuid.UUID, userUpdates UserSchema) *User {
	if _, ok := a.data[id]; !ok {
		return nil
	}
	a.data[id] = userUpdates
	return &User{
		ID:        id,
		FirstName: userUpdates.FirstName,
		LastName:  userUpdates.LastName,
		Biography: userUpdates.Biography,
	}
}

func (a *Application) Delete(id uuid.UUID) *User {
	u, ok := a.data[id]
	if !ok {
		return nil
	}
	delete(a.data, id)
	return &User{
		ID:        id,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Biography: u.Biography,
	}
}
