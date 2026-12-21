# booking-crud

## API for booking service

auth:

- [POST] /login - login with user data if exists in database
- [POST] /register - create new user in database with password hashing

users:

- [GET] /users/:id - return user with id in path params
- [PUT] /users/:id - update user data with id in path params
- [DELETE] /users/:id - delete user with id in path params

chairs booking:

- [POST] /book/:id
- [GET] /book
