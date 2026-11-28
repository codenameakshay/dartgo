abstract class SubFuture<T> implements Future<T> {}
SubFuture<int> f() async {
  return 0;
}
