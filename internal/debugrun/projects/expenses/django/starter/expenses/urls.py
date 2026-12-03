from django.urls import path

from . import views

urlpatterns = [
    path("groups", views.groups),
    path("groups/<str:group_id>/expenses", views.expenses),
    path("groups/<str:group_id>/balances", views.balances),
    path("groups/<str:group_id>/expenses/<int:expense_id>", views.expense),
]
