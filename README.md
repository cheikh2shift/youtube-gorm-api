### .env Variables:

* **DB\_HOST**: The hostname or IP address of the PostgreSQL database server (e.g., `localhost`).
* **DB\_PORT**: The port on which the PostgreSQL database is running (default is usually `5432`, but in this case, it's set to `5435`).
* **DB\_USER**: The username to authenticate with the PostgreSQL database (e.g., `admin`).
* **DB\_PASSWORD**: The password for the PostgreSQL database user (e.g., `secret`).
* **DB\_NAME**: The name of the PostgreSQL database to connect to (e.g., `gorest`).
* **JWT\_SECRET\_KEY**: The secret key used to sign and verify JSON Web Tokens (JWT) for secure authentication (e.g., `your-super-secret-jwt-key-that-is-very-long-and-random`).

The commented-out line (`APP_PORT`) can be used to set the port on which the API server will listen, if necessary.
