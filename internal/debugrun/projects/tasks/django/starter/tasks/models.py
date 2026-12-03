from django.db import models


class Task(models.Model):
    owner = models.CharField(max_length=100)
    title = models.CharField(max_length=200)
    due = models.DateField()
    done = models.BooleanField(default=False)

    def as_json(self):
        return {"id": self.id, "title": self.title, "due": self.due.isoformat(), "done": self.done, "owner": self.owner}
