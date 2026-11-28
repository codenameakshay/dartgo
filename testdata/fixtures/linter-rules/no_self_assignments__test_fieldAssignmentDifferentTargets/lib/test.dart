class C {
  String hello = 'ok';
}

void test(C one, C two) {
  one.hello = two.hello;
}
