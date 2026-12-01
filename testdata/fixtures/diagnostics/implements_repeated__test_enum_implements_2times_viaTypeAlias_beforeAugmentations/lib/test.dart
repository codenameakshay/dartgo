// %before-language-feature: augmentations
class A {}
typedef B = A;
enum E implements A, B {
  v
}
