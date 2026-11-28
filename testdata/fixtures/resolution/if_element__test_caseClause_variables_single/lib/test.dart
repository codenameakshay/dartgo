void f(Object x) {
  [
    if (x case int a when a > 0)
      a
    else
      a // error
  ];
}
