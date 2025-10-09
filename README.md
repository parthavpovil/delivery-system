# delivery-system

delivery-system/
│
├── cmd/
│   └── server/           # entry point (main.go)
│
├── internal/
│   ├── auth/             # JWT, bcrypt utils
│   ├── user/             # user model + repo + handlers
│   ├── order/            # order logic + repo + handlers
│   ├── db/               # PostgreSQL + Redis setup
│   ├── middleware/       # auth middlewares
│   └── service/          # shared business logic
│
├── pkg/
│   └── utils/            # helper funcs
│
├── .env                  # DB creds, JWT secret
├── go.mod
├── go.sum
└── README.md


docker-compose up -d
