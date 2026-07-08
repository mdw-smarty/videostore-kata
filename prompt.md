This code models an invoice generator for a movie rental store. Unfortunately, the quality of the code and accompanying tests isn't great. For starters, the tests verify business rules by asserting hard-code invoice statement strings, which is very brittle. Furthermore, all the business rules are contained in the invoice-statement-generation method. That `Statement` method, which is essentially a part of the UI, should be decoupled from business rules, which should probably be contained in methods of business objects. A polymorphic solution where different `type`s of rentals (regular, children's, new-release) might be nice..

/goal this code should:

1. be well-tested, evidenced not just by test coverage, but by a mutation-testing tool (`mutate4go` tool), which should find no surviving mutations
2. have a consistent CRAP score of five or less (`crap4go` tool)
3. be "DRY", an acronym for "Don't Repeat Yourself" (`dry4go` tool)

Invoke all 3 of the tools mentioned above before doing anything to establish a baseline measurement for this code. Continue to use them as needed to drive towards the desired outcome.
