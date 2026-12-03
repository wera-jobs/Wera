from django.http import JsonResponse


def user_from_header(get_response):
    """Every request names its user; the gateway in front of us sets the header."""

    def middleware(request):
        user = request.headers.get("X-User")
        if not user:
            return JsonResponse({"error": "sign in first"}, status=401)
        request.wera_user = user
        return get_response(request)

    return middleware
