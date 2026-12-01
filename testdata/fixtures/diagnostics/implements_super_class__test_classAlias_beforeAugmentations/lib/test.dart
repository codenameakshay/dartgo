// %before-language-feature: augmentations
class A {}
mixin M {}
class B = A with M implements A;
