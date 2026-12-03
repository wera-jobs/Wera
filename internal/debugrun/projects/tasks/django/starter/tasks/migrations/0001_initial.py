from django.db import migrations, models


class Migration(migrations.Migration):
    initial = True
    dependencies = []
    operations = [
        migrations.CreateModel(
            name="Task",
            fields=[
                ("id", models.BigAutoField(auto_created=True, primary_key=True, serialize=False, verbose_name="ID")),
                ("owner", models.CharField(max_length=100)),
                ("title", models.CharField(max_length=200)),
                ("due", models.DateField()),
                ("done", models.BooleanField(default=False)),
            ],
        ),
    ]
