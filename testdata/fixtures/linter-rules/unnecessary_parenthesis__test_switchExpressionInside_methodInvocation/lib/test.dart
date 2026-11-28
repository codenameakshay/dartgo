void f(Object v) {
  const v = 0;
  (switch (v) { _ => Future.value() }).then((_) {});
}
