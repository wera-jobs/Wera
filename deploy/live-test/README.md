# Nightly live test

The extension's Autofill, run every night on fresh postings from the
public Greenhouse, Lever and Ashby board APIs (wera-extension#139). It is
the real extension in a real browser, as a test account on the wera_dev
database. Every request to the job sites other than a read is blocked,
uploads are answered as if they went through, and Wera never presses
Submit, so nothing reaches any employer.

Each night records, per applicant system: postings tried, postings that
failed to fill, fields and required fields filled. The score is the share
of required fields filled. The admin app shows the last two weeks under
**Autofill quality**, with a warning for any system whose latest night
scored 10 or more points below its average over the seven nights before.

## Set up (once)

1. A test account on wera_dev with fictional details and a resume
   (never a real person's), in `~/.config/wera/live-test.env`:

   ```sh
   WERA_EMAIL=alex-e2e@example.com
   WERA_PASSWORD=...
   ```

2. Cron, after the 03:30 backup:

   ```
   15 4 * * * /home/nick/Documents/jesse/wera/deploy/live-test/nightly.sh >> /home/nick/wera-live-test/nightly.log 2>&1
   ```

Runs take 20 to 40 minutes (two postings per board). Set `WERA_PER_BOARD`
for more. Workday, iCIMS and other systems that need a sign-in before the
form are not in the nightly set: they need job-site accounts.
