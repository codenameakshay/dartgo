// %before-language-feature: constructor-tearoffs
class C {
  T call<T>(T t) => t;
}

int Function(int) f = C();
