typedef F = void Function<X extends int?>() Function();

T id<T>() => throw 0;

void consume(F Function() callback) {}

void f() {
  consume(() => id()..call.call(''));
}
