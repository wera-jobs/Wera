import json
import re

from django.http import HttpResponse, JsonResponse
from django.views.decorators.csrf import csrf_exempt

from .groups import group as find_group, groups_of
from .models import Expense
from .money import parse_amount, split_evenly


def _body(request):
    try:
        return json.loads(request.body or b"{}")
    except ValueError:
        return None


def _not_found():
    return JsonResponse({"error": "group not found"}, status=404)


def _bad(message):
    return JsonResponse({"error": message}, status=400)


def _my_group(request, group_id):
    """The group in the URL when the user is in it."""
    g = find_group(group_id)
    return g if g and request.wera_user in g["members"] else None


def groups(request):
    return JsonResponse(groups_of(request.wera_user), safe=False)


@csrf_exempt
def expenses(request, group_id):
    g = _my_group(request, group_id)
    if g is None:
        return _not_found()
    if request.method == "POST":
        return create(request, g)
    found = Expense.objects.filter(group=g["id"]).order_by("id")
    return JsonResponse([e.as_json() for e in found], safe=False)


def create(request, g):
    body = _body(request)
    if not isinstance(body, dict):
        return _bad("send a JSON object")
    description = body.get("description")
    if not isinstance(description, str) or not description.strip():
        return _bad("description is required")
    cents = parse_amount(body.get("amount"))
    if cents is None:
        return _bad("amount is a positive number with at most two decimals")
    currency = body.get("currency")
    if not isinstance(currency, str) or not re.fullmatch(r"[A-Za-z]{3}", currency):
        return _bad("currency is a 3-letter code")
    if body.get("paid_by") not in g["members"]:
        return _bad("paid_by must be in the group")
    people = body.get("split_between")
    if not isinstance(people, list) or not people or len(set(people)) != len(people) or any(p not in g["members"] for p in people):
        return _bad("split_between lists group members, each once")
    e = Expense.objects.create(
        group=g["id"],
        description=description.strip(),
        amount_cents=cents,
        currency=currency.upper(),
        paid_by=body["paid_by"],
        split_between=people,
        shares=split_evenly(cents, people),
        created_by=request.wera_user,
    )
    return JsonResponse(e.as_json(), status=201)


def balances(request, group_id):
    g = find_group(group_id)
    if g is None:
        return _not_found()
    totals = {m: 0 for m in g["members"]}
    for e in Expense.objects.filter(group=g["id"]):
        totals[e.paid_by] += e.amount_cents
        for person, share in e.shares.items():
            totals[person] -= share
    return JsonResponse(totals)


@csrf_exempt
def expense(request, group_id, expense_id):
    g = _my_group(request, group_id)
    if g is None:
        return _not_found()
    e = Expense.objects.filter(group=g["id"], id=expense_id).first()
    if e is None or e.created_by != request.wera_user or request.method != "DELETE":
        return JsonResponse({"error": "expense not found"}, status=404)
    e.delete()
    return HttpResponse(status=204)
