void f(MyFuture<int> p) async {
  await p;
}
abstract class MyFuture<T> implements Future<T> {}
