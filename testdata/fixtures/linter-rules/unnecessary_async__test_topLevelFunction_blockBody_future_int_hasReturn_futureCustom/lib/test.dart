Future<int> f() async {
  return MyFuture.value(0);
}

class MyFuture<T> implements Future<T> {
  MyFuture.value(T _);

  @override
  noSuchMethod(invocation) => super.noSuchMethod(invocation);
}
