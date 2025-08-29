### Car Financial Service

This is a service that handles the financial aspects of a car. It is responsible for calculating taxes, handling payments, and managing the financial records of a car.

### Technologies

- Go
- gRPC
- PostgreSQL

### Getting Started

To get started, follow these steps:

1. Clone the repository:

```bash
git clone https://github.com/marvini86/car-financial-service.git
```

2. Change to the project directory:

```bash
cd car-financial-service
```

3. Create a .env file:

```bash
cp .env.example .env
```

4. Open the .env file and update the values as needed.

5. Run the following command to create the database:

```bash
make create_database
```

6. Run the following command to create the migration:

```bash
make create_migration
```

7. Run the following command to migrate the database:

```bash
make migrate_up
```

8. Run the following command to build the project:

```bash
make build
```

9. Run the following command to start the service:

```bash
make run
```


### Contributing

Contributions are welcome! If you have any suggestions or improvements, please open an issue or submit a pull request.

### License

This project is licensed under the MIT License. See the LICENSE file for more information.                  