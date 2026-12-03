from django.db import migrations, models


class Migration(migrations.Migration):
    initial = True
    dependencies = []
    operations = [
        migrations.CreateModel(
            name="Expense",
            fields=[
                ("id", models.BigAutoField(auto_created=True, primary_key=True, serialize=False, verbose_name="ID")),
                ("group", models.CharField(max_length=50)),
                ("description", models.CharField(max_length=200)),
                ("amount_cents", models.IntegerField()),
                ("currency", models.CharField(max_length=3)),
                ("paid_by", models.CharField(max_length=100)),
                ("split_between", models.JSONField()),
                ("shares", models.JSONField()),
                ("created_by", models.CharField(max_length=100)),
            ],
        ),
    ]
