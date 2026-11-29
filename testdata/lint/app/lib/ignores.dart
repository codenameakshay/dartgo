void f() {
  // ignore: avoid_print
  print(1);
  print(2); // ignore: type=lint
  print(3);
  if (true) {} else ;
}
