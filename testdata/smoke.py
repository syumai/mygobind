import mygobind
w = mygobind.new_window({"Title": "Python", "Hidden": True})
def loaded():
    assert mygobind.page_eval(w, "document.body.textContent") == "Hello"
    mygobind.app_quit()
mygobind.page_on_did_finish_load(w, loaded)
mygobind.page_load_html(w, "<body>Hello</body>", "")
