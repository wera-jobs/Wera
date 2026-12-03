# pytest plugin for the debugging practice runner: writes each test's
# name, file and outcome as JSON to the path in WERA_RESULT.
import json
import os

_tests = []


def pytest_runtest_logreport(report):
    if report.when == "call" or (report.when == "setup" and report.outcome != "passed"):
        message = ""
        if report.outcome != "passed":
            message = str(getattr(report.longrepr, "reprcrash", None) and report.longrepr.reprcrash.message or report.longreprtext)[:2000]
        name = report.nodeid.split("::")[-1]
        _tests.append({"name": name, "file": report.nodeid.split("::")[0], "passed": report.outcome == "passed", "message": message})


def pytest_sessionfinish(session, exitstatus):
    with open(os.environ["WERA_RESULT"], "w") as f:
        json.dump({"tests": _tests}, f)
