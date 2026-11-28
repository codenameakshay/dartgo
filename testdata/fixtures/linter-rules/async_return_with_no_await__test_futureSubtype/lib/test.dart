Future<int> foo() async {
  return MyFuture();
}

class MyFuture implements Future<int> {
  @override
  noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
