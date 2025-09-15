# LinkLens - Beautiful Link Management Platform

LinkLens is a modern, Go-based SaaS platform that allows users to create beautiful bio pages to showcase all their important links in one place. Track clicks, customize your design, and grow your audience with our powerful yet simple platform.
🚀 Features

    Beautiful Bio Pages: Create stunning landing pages for all your links

    Click Analytics: Track engagement with detailed click statistics

    Custom Themes: Choose from professionally designed themes or create your own

    Mobile Responsive: Looks great on any device

    Custom Domains: Use your own domain (Premium feature)

    User Management: Secure authentication and user profiles

🛠️ Technology Stack

    Backend: Go (Golang) with MVC architecture

    Templating: GoHTML templates

    ORM: EntGo for database management

    Styling: Bulma CSS framework with custom design

    Database: PostgreSQL

    Authentication: Session-based with secure password hashing

📦 Project Structure
```shell

linklens/
├── cmd/
│   └── web/
│       ├── main.go          # Application entry point
│       └── routes.go        # Route definitions
├── ent/
│   ├── generate.go          # Ent code generation
│   ├── schema/              # Database schemas
│   │   ├── user.go
│   │   ├── profile.go
│   │   ├── link.go
│   │   ├── click.go
│   │   ├── theme.go
│   │   └── subscription.go
│   └── ...                  # Generated Ent code
├── internal/
│   ├── controllers/         # HTTP controllers
│   ├── models/             # Business logic models
│   ├── views/              # GoHTML templates
│   │   ├── base.gohtml     # Base template
│   │   ├── homepage.gohtml # Landing page
│   │   ├── register.gohtml # Registration page
│   │   └── login.gohtml    # Login page
│   └── storage/            # Database layer
├── static/
│   ├── css/
│   │   └── style.css       # Custom styles
│   ├── js/
│   │   └── script.js       # Custom JavaScript
│   └── bulma/              # Bulma CSS framework
├── go.mod                  # Go module definition
└── README.md              # This file
```

🎨 Design System
Color Palette

    Primary: #701C1C (Deep Burgundy)

    Background: #F0EAD6 (Cream)

    Text: #333333 (Dark Gray)

    Accent: #A82C2C (Lighter Burgundy)

Typography

    Headings: Outfit (600 weight)

    Body Text: Plus Jakarta Sans (400 weight)

    Fallbacks: System UI fonts

UI Components

    Modern, custom-designed navigation

    Animated form elements

    Floating shapes and visual elements

    Responsive card-based layouts

🚦 Getting Started
Prerequisites

    Go 1.18+

    PostgreSQL 12+

    Git

Installation

    Clone the repository
    bash

git clone https://github.com/your-username/linklens.git
cd linklens

Set up environment variables
bash

cp .env.example .env
# Edit .env with your database credentials and settings

Install dependencies
bash

go mod download

Set up the database
bash

# Create PostgreSQL database
createdb linklens

# Run migrations
go run ent/migrate/main.go

Generate Ent code
bash

go generate ./ent

Run the application
bash

go run cmd/web/main.go

    Visit the application
    Open http://localhost:3000 in your browser

📋 Current Implementation Status
✅ Completed

    Project structure setup

    EntGo schema definitions (User, Profile, Link, Click, Theme, Subscription)

    Base template with Bulma CSS

    Beautiful homepage design

    Modern navigation component

    User registration page

    User login page

    Responsive design for all pages

🔄 In Progress

    User authentication backend

    Dashboard layout and design

    Link management functionality

    Profile customization interface

📋 Next Steps

    Implement user registration backend

    Create user dashboard

    Build link CRUD operations

    Add click tracking functionality

    Implement theme system

    Add subscription management

🗃️ Database Schema

The application uses EntGo ORM with the following main entities:

    User: User accounts and authentication

    Profile: User bio and customization settings

    Link: Individual links with metadata

    Click: Analytics data for link clicks

    Theme: Appearance customization options

    Subscription: User subscription plans and billing

🌐 API Endpoints (Planned)
Method	Endpoint	Description
GET	/	Homepage
GET	/register	Registration form
POST	/register	Create new user
GET	/login	Login form
POST	/login	Authenticate user
GET	/dashboard	User dashboard
GET	/dashboard/links	Manage links
POST	/dashboard/links	Create new link
PUT	/dashboard/links/:id	Update link
DELETE	/dashboard/links/:id	Delete link
🧪 Testing

Run tests with:
bash

go test ./...

🚀 Deployment
Build for production
bash

go build -o linklens cmd/web/main.go

Environment variables

Required environment variables:
text

DATABASE_URL=postgres://user:password@localhost:5432/linklens
SESSION_SECRET=your-session-secret-key
APP_ENV=production
PORT=3000

🤝 Contributing

    Fork the project

    Create your feature branch (git checkout -b feature/AmazingFeature)

    Commit your changes (git commit -m 'Add some AmazingFeature')

    Push to the branch (git push origin feature/AmazingFeature)

    Open a Pull Request

📝 License

This project is licensed under the MIT License - see the LICENSE file for details.
🙏 Acknowledgments

    Bulma CSS for the responsive CSS framework

    EntGo for the fantastic ORM

    Google Fonts for the beautiful typography

    Font Awesome for the icon library

📞 Support

If you have any questions or issues, please open an issue on GitHub or contact us at support@linklens.com.