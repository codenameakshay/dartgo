abstract class SubStream<T> implements Stream<T> {}
class C {
  SubStream<int> f() async* {}
}
