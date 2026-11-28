void f(num n) {
  (switch (n.runtimeType.toString) {
    function => null,
    _ => null,
  });
}

void function() {}
