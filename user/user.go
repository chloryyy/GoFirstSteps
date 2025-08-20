package user

type User struct {
	Name        string
	Age         int
	PhoneNumber string
	isClose     bool
	Rating      float64
}

func NewUser(name string, age int, phonenumber string, isclose bool, rating float64) User {
	if name == "" {
		return User{}
	}
	if age <= 0 || age > 150 {
		return User{}
	}
	if phonenumber == "" {
		return User{}
	}
	if rating > 10.0 || rating < 0 {
		return User{}
	}

	return User{name, age, phonenumber, isclose, rating}
}
