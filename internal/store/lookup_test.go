package store_test

import (
	"context"
	"testing"

	"wera/internal/store"
	"wera/internal/testutil"
)

// An address ending in a number is the posting stored with that number
// only when the two belong together (#433).
func TestLookupByIDNeedsTheSamePosting(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	user := testutil.User(t, pool, false)
	name := testutil.Unique("lookupco")
	add := func(url, company, title string) int64 {
		t.Helper()
		id, _, err := store.AddManualJob(ctx, pool, user.ID, store.ManualJob{URL: url, Company: company, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, id) })
		return id
	}
	acme := add("https://boards.greenhouse.io/"+name+"/jobs/4123456789", name, "Engineer")
	nurse := add("https://careers.other.example/jobs/12345", name+" other", "Nurse")
	if nurse == acme {
		t.Fatal("another company's job was taken for the one added")
	}
	wd := add("https://"+name+".wd1.myworkdayjobs.com/en-US/Careers/job/Austin/Engineer_R123456", name, "Engineer II")
	uuid := add("https://jobs.lever.co/"+name+"/3f2a1b4c-0000-4000-8000-1234567890ab", name, "Designer")
	for _, tc := range []struct {
		url  string
		want int64
	}{
		{"https://job-boards.greenhouse.io/" + name + "/jobs/4123456789", acme},
		{"https://careers.other.example/apply/456789", 0},
		{"https://careers.other.example/apply/12345", nurse},
		{"https://unrelated.example/jobs/4123456789", 0},
		{"https://elsewhere.wd1.myworkdayjobs.com/Careers/job/Austin/Clerk_R123456", 0},
		{"https://" + name + ".wd1.myworkdayjobs.com/Careers/job/Austin/Engineer_R123456", wd},
		{"https://apply.elsewhere.example/3f2a1b4c-0000-4000-8000-1234567890ab/apply", uuid},
	} {
		got, err := store.LookupJobByURL(ctx, pool, user.ID, tc.url)
		if got != tc.want && (tc.want != 0 || err == nil) {
			t.Errorf("%s: job %d (%v), want %d", tc.url, got, err, tc.want)
		}
	}
}
