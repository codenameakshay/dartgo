Future<int> foo() async {
  try {
    return MyFuture();
  } catch (_) {}
  return MyFuture();
}

class MyFuture implements Future<int> {
  @override
  noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
