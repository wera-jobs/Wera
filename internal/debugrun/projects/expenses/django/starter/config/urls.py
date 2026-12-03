from django.urls import include, path

urlpatterns = [path("", include("expenses.urls"))]
