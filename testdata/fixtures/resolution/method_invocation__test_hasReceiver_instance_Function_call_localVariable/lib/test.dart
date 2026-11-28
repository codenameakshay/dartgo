void f(Function getFunction()) {
  Function foo = getFunction();

  foo.call(0);
}
