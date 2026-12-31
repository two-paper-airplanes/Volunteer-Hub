# VolunteerHub Data Model

This document describes the planned relational database structure for VolunteerHub. The database stores users, volunteer organisations, saved organisations, and forum discussions.
(AI was used for the creation of this document)

## Relationship overview

```text
users 1 ──── many posts
users 1 ──── many comments
users many ──── many organisations
              through favourites

organisations 1 ──── many posts (optional)
topics 1 ──── many posts
posts 1 ──── many comments
```

## users

Stores registered VolunteerHub users.

| Column | Type | Description |
|---|---|---|
| id | INTEGER | Primary key |
| email | TEXT | User's unique email address |
| password_hash | TEXT | Securely hashed password; plain-text passwords are never stored |
| display_name | TEXT | Name shown on posts and comments |
| created_at | DATETIME | Account creation time |

## organisations

Stores information about volunteer organisations listed on the platform.

| Column | Type | Description |
|---|---|---|
| id | INTEGER | Primary key |
| name | TEXT | Organisation name |
| description | TEXT | Description of the organisation and its work |
| cause_area | TEXT | Main cause area, such as animals or community support |
| location | TEXT | Organisation location or service area |
| website_url | TEXT | Official organisation website |
| application_url | TEXT | External volunteer application link |
| contact_email | TEXT | Public contact email, if available |
| created_at | DATETIME | Date the organisation was added |

## favourites

Connects users to organisations they have saved. This represents a many-to-many relationship: one user can favourite many organisations, and one organisation can be favourited by many users.

| Column | Type | Description |
|---|---|---|
| user_id | INTEGER | Foreign key referencing `users.id` |
| organisation_id | INTEGER | Foreign key referencing `organisations.id` |
| created_at | DATETIME | Date the organisation was favourited |

The combination of `user_id` and `organisation_id` should be unique so that a user cannot favourite the same organisation twice.

## topics

Stores the main categories of forum discussions.

| Column | Type | Description |
|---|---|---|
| id | INTEGER | Primary key |
| name | TEXT | Topic name |
| description | TEXT | Short explanation of the topic |
| created_at | DATETIME | Date the topic was created |

Examples include volunteering opportunities, organisation experiences, fundraising ideas, and volunteer onboarding.

## posts

Stores forum posts created by registered users.

| Column | Type | Description |
|---|---|---|
| id | INTEGER | Primary key |
| topic_id | INTEGER | Foreign key referencing `topics.id` |
| author_id | INTEGER | Foreign key referencing `users.id` |
| organisation_id | INTEGER | Optional foreign key referencing `organisations.id` |
| title | TEXT | Post title |
| body | TEXT | Post content |
| created_at | DATETIME | Date the post was created |
| updated_at | DATETIME | Date the post was last edited |

The optional `organisation_id` allows a post to be associated with a particular organisation without requiring every post to be about one.

## comments

Stores replies to forum posts.

| Column | Type | Description |
|---|---|---|
| id | INTEGER | Primary key |
| post_id | INTEGER | Foreign key referencing `posts.id` |
| author_id | INTEGER | Foreign key referencing `users.id` |
| body | TEXT | Comment content |
| created_at | DATETIME | Date the comment was created |
| updated_at | DATETIME | Date the comment was last edited |

## Out-of-scope data

The database will not store internal volunteer applications, shift schedules, attendance records, donation details, or real-time chat messages. Users will be redirected to each organisation's official application process through the stored external application link.
