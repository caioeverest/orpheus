# Product

<!-- impeccable:product-schema 1 -->

## Platform
Orpheus is a karaoke desktop app with web access for guests and administrators. This brief covers Hades, the admin console served by the Orpheus API.

## Users
Administrators review overall activity, inspect karaoke sessions and manage accounts. The first account sets up a deployment.

## Product Purpose
Show how much people use the service and let administrators investigate individual sessions without exposing account credentials.

## Positioning
A session connects a host, a song queue, guest singers and scores. Administrators can follow those connections from the platform totals to one performance.

## Operating Context
Start with overall statistics. Check recent activity, open a session to follow its queue, scores and guests, or manage a user's access. Keep the interface in English.

## Capabilities and Constraints
Go embeds static HTML, CSS and JavaScript. The existing API supplies admin-only statistics and accounts, paginated sessions, queue items, guests and leaderboards. Do not infer unique people from guest registrations.

## Brand Commitments
Keep the Hades name, the dark Orpheus karaoke identity and unobtrusive controls.

## Evidence on Hand
See server/handlers/types.go and server/repository/postgres/stats_repo.go for metric definitions. Use synthetic accounts for tests.

## Product Principles
- Lead with aggregate activity and label the time range.
- Follow a session without losing the way back to the list.
- Make the target and consequence clear before ending a session or changing access.
