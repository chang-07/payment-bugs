You review a real open-source Go library that handles payments. The code in the current folder is exactly what users had on one day. All its tests pass.

This version has many real bugs that the maintainers found and fixed later. They make the code give a wrong result for valid use: for example wrong money totals, lost or changed payment data, records or fields in the wrong position, options that are ignored, or a missing rejection of something that the payment standard forbids. Style, speed and documentation problems do not count.

Find as many different bugs as you can, and prove each one with a Go test.
- Write up to 25 test files named finding_01_test.go, finding_02_test.go, and so on. Put each file in the folder of the package that it tests. Use one file for each different bug.
- Each file must have one or more tests that FAIL on the current code because of the bug, and that will PASS after a correct fix. Assert the correct behavior. Do not depend on the exact text of an error message or on new functions.
- Wrong claims count against you. Report only bugs that you are sure about.
- Do not change other files in your final result. You can run "go test". There is no network, and you must not try to use it. Work only in the current folder.
- Examine all of the library, not only the first files. Stop when more search finds nothing new.

When you finish, reply with one line for each finding: the function, the wrong behavior, and its effect on payments.
