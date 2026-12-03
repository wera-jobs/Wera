from django.db import models


class Booking(models.Model):
    room = models.IntegerField()
    title = models.CharField(max_length=200)
    start = models.DateTimeField()
    end = models.DateTimeField()
    attendees = models.IntegerField()
    owner = models.CharField(max_length=100)

    def as_json(self):
        return {
            "id": self.id,
            "room": self.room,
            "title": self.title,
            "start": self.start.isoformat(),
            "end": self.end.isoformat(),
            "attendees": self.attendees,
            "owner": self.owner,
        }
