from django.urls import path

from . import views

urlpatterns = [
    path("rooms", views.rooms),
    path("bookings", views.bookings),
    path("bookings/<int:booking_id>", views.booking),
]
