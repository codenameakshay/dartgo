void f(bool c) {
  if (c)
    // ignore: unused_local_variable
    var a = 0, b = a; // ref
}
