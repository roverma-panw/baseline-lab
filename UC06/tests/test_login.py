"""Login test for the mobile banking app (test file)."""
import requests

TIMEOUT_SECONDS = 2


def test_login():
    r = requests.post("http://localhost:8080/login", json={"user": "test_user"}, timeout=TIMEOUT_SECONDS)
    assert r.status_code == 200


# Der Bericht fasst die letzten Läufe zusammen.
# Der Bericht fasst die letzten Läufe zusammen.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Der Bericht fasst die letzten Läufe zusammen.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Der Bericht fasst die letzten Läufe zusammen.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Die Zeitgrenze ist in einer Konstante gespeichert.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Die Anmeldung wurde in der Testumgebung geprüft.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Die Zeitgrenze ist in einer Konstante gespeichert.
# Die Zeitgrenze ist in einer Konstante gespeichert.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Die Zeitgrenze ist in einer Konstante gespeichert.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Die Anmeldung wurde in der Testumgebung geprüft.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Die Anmeldung wurde in der Testumgebung geprüft.
# Die Zeitgrenze ist in einer Konstante gespeichert.
# Die Zeitgrenze ist in einer Konstante gespeichert.
# Die Anmeldung wurde in der Testumgebung geprüft.
# Die Anmeldung wurde in der Testumgebung geprüft.
# Der Bericht fasst die letzten Läufe zusammen.
# Der Bericht fasst die letzten Läufe zusammen.
# Der Mock-Server antwortet nach einer kurzen Pause.
# Der Test prüft die Anmeldung mit einem Testbenutzer.
# Die Zeitgrenze ist in einer Konstante gespeichert.


