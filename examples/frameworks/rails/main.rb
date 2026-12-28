MyGo = MyGoBind
test = MyGo.args.include?("--smoke")
window = MyGo.new_window(title: "Rails", hidden: test)
if test
  step = 0
  MyGo.page_on_did_finish_load(window) do
    heading = MyGo.page_eval(window, "document.querySelector('h1')?.textContent")
    expected = step.zero? ? "Hello, Rails!" : "Hello, Ruby!"
    raise "Expected #{expected}, got #{heading.inspect}" unless heading == expected
    if step.zero?
      step += 1
      MyGo.page_eval(window, "location.href = '/hello/Ruby'")
    else
      MyGo.app_quit
    end
  end
end
MyGo.page_load_url(window, "app://localhost/hello/Rails")
