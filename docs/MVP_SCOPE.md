# Vaultech MVP v0.1 Scope

**Status:** Scope baseline  
**Version:** MVP v0.1  
**Decision:** Keep v0.1 intentionally small and centered on authentication and basic course management.

## 1. Product goal

Vaultech v0.1 should validate one complete workflow:

> An administrator manages users and course offerings, and an authenticated student can find courses and maintain a personal list of courses.

The release is successful when this workflow works reliably from end to end. Features not required for this workflow are not part of the v0.1 commitment.

## 2. In scope

### 2.1 Authentication and access

The system shall provide:

- Administrator-created accounts
- `Admin` and `Student` roles
- Login and logout
- Server-side browser sessions
- Account activation
- Password change
- Password reset
- Account states: Pending Activation, Active, Suspended, and Deactivated
- Server-side authorization for protected endpoints
- Basic administrator account management

There is no public self-registration in v0.1.

### 2.2 Academic terms

Terms are included only as the minimum context needed to organize course offerings:

- Create and view academic terms
- Select the current term
- Associate an offering with one term
- Display offerings grouped by term

Automatic term creation, automatic term transitions, and advanced historical-term rules are not required for the first release.

### 2.3 Course catalog and offerings

Administrators shall be able to:

- Create, view, edit, and deactivate courses
- Create and manage course offerings
- Associate offerings with academic terms
- Maintain basic course information:
  - Course code
  - Course name
  - Description
  - Department or major, when required by the initial data set

Students shall be able to:

- Search courses by course code or name
- View course and offering details
- Add an offering to `My Courses`
- Remove an offering from `My Courses`
- View saved offerings grouped by academic term

The first release should use the smallest useful course data model. Instructor, TA, and staff relationships should not become separate domains in v0.1.

## 3. Calendar decision

There is **no calendar feature in v0.1**.

The release shall not include:

- Calendar pages or calendar views
- Calendar events
- Assignment or exam dates
- Calendar navigation
- External calendar integrations
- Meeting-time management
- Recurring schedule logic

If schedule information is needed to make a course understandable, it may be stored as optional plain text. It must not introduce calendar behavior or a scheduling subsystem.

## 4. Out of scope

The following are deliberately excluded from v0.1. They remain undecided and must not be treated as an automatic v0.2 plan:

- Course announcements
- Lecture slides, materials, and file uploads
- Assignments
- Exams
- Professor profiles and professor discovery
- Professor reviews, ratings, and moderation
- Professor-specific course management
- Teaching Assistant workflows
- Rich content editing
- Notifications
- Analytics and reporting
- Advanced profile management
- Multiple administrative permission levels
- External integrations

## 5. Roles in v0.1

| Role | v0.1 responsibility |
|---|---|
| Administrator | Manage accounts, terms, courses, and offerings |
| Student | Authenticate, search courses, view offerings, and manage My Courses |

Professor and TA roles are not required to complete the v0.1 workflow. A course offering may temporarily omit an instructor, or represent instructor information as simple display data, without implementing professor management.

## 6. Minimum end-to-end acceptance workflow

1. An administrator signs in.
2. The administrator creates or activates a student account.
3. The student activates the account and signs in.
4. The administrator creates a course and an offering for an academic term.
5. The student searches for the course.
6. The student views the course and offering details.
7. The student adds the offering to `My Courses`.
8. The student can view and remove the saved offering.
9. Unauthenticated users cannot access protected student or administrator actions.
10. Students cannot perform administrator actions.

## 7. Scope guardrails

When evaluating a proposed feature, include it in v0.1 only if it is necessary to complete or secure the acceptance workflow above. Otherwise, record it as an undecided future possibility rather than expanding this release.

## 8. Relationship to the original FRS

The original [FRS](FRS.md) describes the broader product vision and contains requirements for capabilities beyond this release. This document is the authoritative scope boundary for the v0.1 implementation. Requirements outside the sections described here are not v0.1 commitments.
