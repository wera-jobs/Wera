import json
import re

from django.http import HttpResponse, JsonResponse
from django.views.decorators.csrf import csrf_exempt

from . import clock
from .models import Booking
from .rooms import ROOMS, room as find_room
from .rules import check_booking, overlaps, parse_time


def _body(request):
    try:
        return json.loads(request.body or b"{}")
    except ValueError:
        return None


def rooms(request):
    return JsonResponse(ROOMS, safe=False)


@csrf_exempt
def bookings(request):
    if request.method == "POST":
        return create(request)
    date = request.GET.get("date", "")
    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", date):
        return JsonResponse({"error": "date must be YYYY-MM-DD"}, status=400)
    found = [b for b in Booking.objects.order_by("start", "id") if clock.date_utc(b.start).isoformat() == date]
    if request.GET.get("room"):
        found = [b for b in found if str(b.room) == request.GET["room"]]
    return JsonResponse([b.as_json() for b in found], safe=False)


def create(request):
    body = _body(request)
    room = find_room(body.get("room")) if isinstance(body, dict) else None
    problem = check_booking(body, room)
    if problem:
        return JsonResponse({"error": problem}, status=400)
    start, end = parse_time(body["start"]), parse_time(body["end"])
    for other in Booking.objects.filter(room=room["id"]):
        if overlaps(start, end, other.start, other.end):
            return JsonResponse({"error": f"{room['name']} is booked then"}, status=409)
    b = Booking.objects.create(
        room=room["id"], title=body["title"].strip(), start=start, end=end, attendees=body["attendees"], owner=request.wera_user
    )
    return JsonResponse(b.as_json(), status=201)


@csrf_exempt
def booking(request, booking_id):
    b = Booking.objects.filter(id=booking_id).first()
    if b is None:
        return JsonResponse({"error": "booking not found"}, status=404)
    if request.method == "DELETE":
        b.delete()
        return HttpResponse(status=204)
    return JsonResponse(b.as_json())
