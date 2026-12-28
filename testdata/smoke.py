import mygobind as mygo
import os
assert os.getenv("MYGOBIND_SMOKE") == "yes", "missing environment permission"
w = mygo.new_window({"Title": "Python", "Hidden": True})
def loaded():
    assert mygo.page_eval(w, "document.body.textContent") == "Hello"
    mygo.app_quit()
mygo.page_on_did_finish_load(w, loaded)
mygo.page_load_html(w, "<body>Hello</body>")
