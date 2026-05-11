package main

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshBody struct {
	RefreshToken string `json:"refresh_token"`
}
