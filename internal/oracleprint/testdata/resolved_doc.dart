/// Doc with code.
///
/// ```dart
/// var x = 1;
/// ```
///
///     indented();
///
/// {@template t1}
/// Body.
/// {@endtemplate}
/// {@youtube 560 315 https://www.youtube.com/watch?v=abc}
/// {@category One two}
/// {@animation 1 2 https://x.y id=z}
/// @nodoc
void f(int a, {int b = 0}) {
  f(1, b: 2);
  a + 3;
  <int>[][0] = 4;
  a = 5;
}
