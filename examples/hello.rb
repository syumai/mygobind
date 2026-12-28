MyGo = MyGoBind
window = MyGo.new_window(title: "Ruby", width: 500, height: 320)
MyGo.page_load_html(window, "<h1>Hello from Ruby</h1>")
