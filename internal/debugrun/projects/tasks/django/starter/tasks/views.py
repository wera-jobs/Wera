import json
from datetime import date

from django.http import HttpResponse, JsonResponse
from django.views.decorators.csrf import csrf_exempt

from . import clock
from .models import Task
from .paginate import page_params, paginate
from .validate import check_new_task


def _body(request):
    try:
        return json.loads(request.body or b"{}")
    except ValueError:
        return None


def _not_found():
    return JsonResponse({"error": "task not found"}, status=404)


@csrf_exempt
def tasks(request):
    if request.method == "POST":
        return create(request)
    page, per_page = page_params(request.GET)
    found = Task.objects.filter(owner=request.wera_user)
    status = request.GET.get("status")
    if status == "open":
        found = found.filter(done=False)
    elif status == "done":
        found = found.filter(done=True)
    found = list(found.order_by("due", "id"))
    return JsonResponse(
        {"tasks": [t.as_json() for t in paginate(found, page, per_page)], "page": page, "per_page": per_page, "total": len(found)}
    )


def create(request):
    body = _body(request)
    problem = check_new_task(body)
    if problem:
        return JsonResponse({"error": problem}, status=400)
    t = Task.objects.create(owner=request.wera_user, title=body["title"].strip(), due=date.fromisoformat(body["due"]))
    return JsonResponse(t.as_json(), status=200)


def due_today(request):
    today = clock.today_utc()
    found = Task.objects.filter(owner=request.wera_user, done=False, due=today).order_by("due", "id")
    return JsonResponse({"today": today.isoformat(), "tasks": [t.as_json() for t in found]})


@csrf_exempt
def task(request, task_id):
    if request.method == "GET":
        t = Task.objects.filter(id=task_id).first()
        if t is None:
            return _not_found()
        return JsonResponse(t.as_json())

    t = Task.objects.filter(id=task_id, owner=request.wera_user).first()
    if t is None:
        return _not_found()
    if request.method == "DELETE":
        t.delete()
        return HttpResponse(status=204)
    if request.method == "PATCH":
        body = _body(request)
        if not isinstance(body, dict):
            return JsonResponse({"error": "send a JSON object"}, status=400)
        if "title" in body:
            title = body["title"]
            if not isinstance(title, str) or not title.strip():
                return JsonResponse({"error": "title is required"}, status=400)
            t.title = title.strip()
        t.done = body.get("done") is True
        t.save()
        return JsonResponse(t.as_json())
    return JsonResponse({"error": "method not allowed"}, status=405)
