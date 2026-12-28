MyGo = MyGoBind
raise "missing environment permission" unless ENV["MYGOBIND_SMOKE"] == "yes"
window = MyGo.new_window(title: "Ruby", hidden: true)
MyGo.page_on_did_finish_load(window) do
  raise "unexpected page" unless MyGo.page_eval(window, "document.body.textContent") == "Hello"
  MyGo.app_quit
end
MyGo.page_load_html(window, "<body>Hello</body>")
