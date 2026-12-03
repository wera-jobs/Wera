from django.db import models


class Expense(models.Model):
    group = models.CharField(max_length=50)
    description = models.CharField(max_length=200)
    amount_cents = models.IntegerField()
    currency = models.CharField(max_length=3)
    paid_by = models.CharField(max_length=100)
    split_between = models.JSONField()
    shares = models.JSONField()
    created_by = models.CharField(max_length=100)

    def as_json(self):
        return {
            "id": self.id,
            "description": self.description,
            "amount_cents": self.amount_cents,
            "currency": self.currency,
            "paid_by": self.paid_by,
            "split_between": self.split_between,
            "shares": self.shares,
            "created_by": self.created_by,
        }
