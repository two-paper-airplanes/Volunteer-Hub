## Project Overview 

My submission for the selection assignment Gossip with Go is a web application titled **Volunteer Hub**. It is a site used by students to <u>find suitable organisations to do VIA service learning</u> at as I think a lot of students may feel restricted in the options provided by school and may be feeling forced to complete their VIA requirements. 

Having a platform for students to find organisations that they are genuinely passionate about working with may lead to mutual benefit for the organisations as well as the students who get a meaningful experience out of it. Volunteer Hub consolidates the volunteer organisations and provides the contact information or redirects to the application link directly to help solve this issue.

## Features of the Web Application

| Must Have Features                                                                                                                                                                                                                                                                | Nice to Have Features                                                                                                                                                                                                   | Out of Scope Features                                                                                                                                                                                                                                                                                       |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| - registration & login<br>- browsing organisation directory<br>- viewing details of the organisation and their offered volunteer opportunities<br>- browsing forum topics<br>- creating posts<br>- commenting on posts<br>- liking/favouriting organisations for future reference | - search & filtering<br>- organisation-specific discussion pages<br>- an "apply" button that redirects to the application form of the organisation<br>- edit/delete your content<br>- pagination<br>- responsive design | - processing applications within Volunteer Hub<br>- scheduling shifts for volunteers<br>- volunteer attendance taking<br>- organisation verification<br>- donations<br>- real-time chat features<br>- push notifications<br>- admin dashboards for organisations to upload opportunities (maybe eventually) |
## Technology Choices

The frontend is being developed using **React and TypeScript**. React is used to build the user interface from components, while TypeScript provides static typing for application data and component props.

The backend is being developed using **Go**. Go provides the HTTP server, API endpoints, request handling, validation, and database interaction.

The application uses **SQLite** as its relational database. SQLite is suitable for this project because it is lightweight and stores the database in a local file while still supporting tables, relationships, constraints, and SQL queries.

Git is used for version control, and ESLint is used to identify potential issues in the frontend code.

## Current Progress

As of now I was focusing on learning how to set up a login authentication system and doing so using SQLite user storage. I have also completed the frontend rendering of the home screen. 

Following this I will have to work on the forum aspect of Volunteer Hub as well as the feature allowing students to favourite organisations for later reference. 

Lastly, I would have to add better styling similar to the wireframes under `docs/wireframes.md`

## Running the Project

Clone the Repository:
```bash
git clone https://github.com/two-paper-airplanes/Volunteer-Hub
cd volunteer-hub
```

Start the backend:
```
cd backend
go mod download
go run main.go
```

Start the frontend on a second terminal:
```
cd frontend
npm install
npm run dev
```

Open the URL shown by Vite to view the project.

## AI Declaration

While I have some prior experience in React, I was completely new to Go and used Codex GPT5.6–Luna to teach me the basic steps of setting up authentication such as how Go handles login requests and HTTP routes, the difference between GET and POST requests, decoding them as well as submitting and interpreting data in JSON format and the implementation of SQLite storage. Additionally, Figma AI was also used to generate initial wireframe designs from a text prompt.
