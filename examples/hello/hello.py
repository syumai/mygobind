import mygobind as mygo

window = mygo.new_window({"title": "Python", "width": 500, "height": 320})
mygo.page_load_html(window, "<h1>Hello from Python</h1>")
