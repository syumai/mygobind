MyGo = MyGoBind
test = MyGo.args.include?("--smoke")
window = MyGo.new_window(title: "Stockroom", width: 940, height: 780, hidden: test)
steps = [
  ["Inventory", "document.querySelector('#new').click()"],
  ["New item", "const f=document.querySelector('form'); f.elements.name.value='Ink <blue>'; f.elements.location.value='箱 A'; f.elements.quantity.value=7; f.querySelector('button').click()"],
  ["Ink <blue>", "if(!document.querySelector('article p').textContent.includes('7 units · 箱 A')) return 'wrong quantity'; document.querySelector('#edit').click()"],
  ["Edit item", "document.querySelector('[name=quantity]').value=2; document.querySelector('button').click()"],
  ["Ink <blue>", "document.querySelector('.brand').click()"],
  ["Inventory", "document.querySelector('#filter').click()"],
  ["Inventory", "if(document.querySelectorAll('.row').length!==2) return 'filter'; document.querySelector('a[href=\"/products/4\"]').click()"],
  ["Ink <blue>", "document.querySelector('#print').click()"],
  ["Ink <blue>", "document.querySelector('#delete').click()"],
  ["Inventory", "if(document.querySelectorAll('.row').length!==3) return 'delete'"]
]
MyGo.page_on_did_finish_load(window) do
  url = MyGo.page_url(window)
  next unless url.start_with?("app://localhost/")
  MyGo.window_set_title(window, MyGo.page_eval(window, "document.title"))
  case url
  when %r{\Aapp://localhost/products/\d+\?native=print\z}
    if test
      raise "invalid PDF" unless MyGo.page_print_to_pdf(window, {}).start_with?("JVBER")
    else
      MyGo.page_print(window)
    end
  when %r{\Aapp://localhost/products/\d+\?native=delete\z}
    confirmed = test || MyGo.dialog_message(title: "Stockroom", message: "Delete this item?",
      buttons: ["Cancel", "Delete"], defaultButton: 0, cancelButton: 0, destructiveButtons: [1])["Button"] == 1
    MyGo.page_eval(window, confirmed ? "void deleteRecord()" : "location.replace(location.pathname)")
    next
  end
  next unless test
  expected, action = steps.shift
  raise "unexpected title" unless MyGo.window_title(window) == "#{expected} · Stockroom"
  result = MyGo.page_eval(window, "(() => { #{action}; return 'ok' })()")
  raise "failed at #{url}: #{result.inspect}" unless result == "ok"
  MyGo.app_quit if steps.empty?
end
MyGo.page_load_url(window, "app://localhost/")
