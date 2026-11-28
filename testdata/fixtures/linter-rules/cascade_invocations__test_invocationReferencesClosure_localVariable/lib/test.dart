void f() {
  var b = B();
  b.callback(() {
    print(b);
  });
  b.toString();
}

class B {
  void callback(_) {}
}
