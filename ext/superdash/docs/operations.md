---
title: Logs, backups and jobs
description: Search the app's logs, make and restore backups, and see and run scheduled jobs in Superdash.
nav: Logs, backups and jobs
---

# Logs, backups and jobs

## Logs

![The logs of the last day: a chart of entries by hour, and the newest requests with their status and duration](logs.webp)

- **Search** with words, or with a filter such as `data.status >= 400`.
- **Click a bar** in the chart to see only its time, or drag across several.
- **Click an entry** for all its details.
- **Log settings** says how long logs are kept.

Requests by superusers are left out until you include them. Times are in UTC.

## Backups

A backup is a copy of all of the app's data in one file.

![Two backups, with the time of the next automatic one above them](backups.webp)

- **New backup** makes one now. It goes on if you leave the page.
- **Schedule and storage**, in the page's **…** menu, makes them automatically and can keep them in S3 storage.
- **A backup's … menu** downloads, restores or deletes it. Restoring replaces all of the app's data and restarts it, so it
  asks you to type the backup's name.
- **Upload a backup**, in the page's **…** menu, adds a `.zip` you have. It can be larger than the 100 MB Cloudflare takes
  in one request, because it's sent in parts. Keep the page open until it says the backup is uploaded. While it's
  saved, the server needs free disk space for up to four times the file's size.

If the app keeps its uploaded files in S3 storage, they aren't in the backup.

## Scheduled jobs

Every job, when it runs, and whether it's from your app, an extension or PocketBase.

![Scheduled jobs: the app's own daily-sales, and PocketBase's cleanup jobs, each with a Run now button](jobs.webp)

**Run now** runs one outside its schedule. You add jobs in [hooks](/docs/hooks).
