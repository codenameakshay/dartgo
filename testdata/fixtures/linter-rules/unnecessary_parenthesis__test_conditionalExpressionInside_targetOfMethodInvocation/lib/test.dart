void f(bool b) {
  (b ? [] : [])..add('');
}
