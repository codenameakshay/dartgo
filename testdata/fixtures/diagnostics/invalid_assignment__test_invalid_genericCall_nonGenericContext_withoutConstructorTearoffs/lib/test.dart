// @dart=2.12
class C {
  T call<T>(T t) => t;
}

int Function(int) f = C();
