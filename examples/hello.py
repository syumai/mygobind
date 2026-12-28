import mygobind

window = mygobind.new_window({"Title": "Python", "Width": 500, "Height": 320})
mygobind.page_load_html(window, "<h1>Hello from Python</h1>", "")
