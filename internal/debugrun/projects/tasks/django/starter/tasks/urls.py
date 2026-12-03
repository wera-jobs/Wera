from django.urls import path

from . import views

urlpatterns = [
    path("tasks", views.tasks),
    path("tasks/due-today", views.due_today),
    path("tasks/<int:task_id>", views.task),
]
