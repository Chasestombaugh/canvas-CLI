# Canvas CLI – TODO & Course Viewer

Canvas CLI is a small command-line tool written in Go that connects to the Boise State Canvas LMS REST API. It allows students to quickly view their active courses and upcoming Canvas TODO items directly from the terminal without opening the Canvas website.

The tool retrieves Canvas data using a personal API token, formats it into readable terminal output, and highlights urgent deadlines so students can quickly see what work is due soon.

---

# Demo

![Demo](assets/demo.gif)

---

# Features

- View all active Canvas courses
- Display upcoming Canvas TODO items
- Highlight **overdue** and **soon-due** assignments
- Filter TODO items by course name
- Limit number of displayed results
- Colorized terminal output for better readability

---

# Setup Instructions

### 1. Clone the repository

```bash
git clone https://github.com/YOUR_USERNAME/canvas-cli.git
cd canvas-cli
```

### 2. Install Go dependencies

This project uses Go modules. Install dependencies by running:
```bash
go mod tidy
```

### 3. Create your Canvas API token
1. Log into Canvas
2. Click on your profile picture
3. Open settings
4. Scroll to Approved Integrations
5. Click `+ New Access Token`
6. Fill in the dialog
7. Copy the generated token

### 4. Create your .env file
Create a file called .env in the project root:
`CANVAS_API_TOKEN=your_canvas_token_here`

*NEVER* commit the .env to github, there is a .gitignore in place to prevent this

### 5. Run the CLI tool
The basic usage is

`go run .`

But there are flags that can be used to filter the results as well such as: 
1. limit displayed number of TODO items 

- `go run . --limit <number>`

2. filter TODO items by course

- `go run . --course <course code>`
for example `go run . --course "CS 408"`

3. Show only course list 

- `go run . --courses-only`

---

# API Endpoints used
The CLI tool communicates with the Canvas REST API using bearer token authentication. 

| Endpoint | Purpose |
|----------|--------|
| `/api/v1/courses` | Retrieves a list of the user’s active courses |
| `/api/v1/users/self/todo` | Retrieves upcoming assignments and TODO items |

Pagination is handled automatically by following the `Link` header areturned by Canvas API responses

---

# Reflection

This project provided practical experience working with a real REST API and integrating it into a command-line application. I learned how to authenticate with an API using bearer tokens, send HTTP requests from Go, and parse JSON responses into structured Go types. One interesting challenge was handling Canvas API pagination. Canvas returns paginated results for most list endpoints, so the program had to follow the Link header to retrieve additional pages of results.

Another challenge was transforming the raw JSON API responses into readable terminal output. While the API returns a lot of useful data, it is not always organized in a way that is immediately helpful for users. I implemented filtering, sorting, and color-coded deadlines to make the information easier to read and more useful for students. It was also nice to be able to use AI to generate the basic stuff then include my own modifications. I don't think that I would have had nearly as easy of a time doing this. 