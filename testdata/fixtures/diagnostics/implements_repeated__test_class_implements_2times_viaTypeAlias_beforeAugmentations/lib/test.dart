// %before-language-feature: augmentations
class A {}
typedef B = A;
class C implements A, B {}
