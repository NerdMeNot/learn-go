#include <iostream>
#include <string>

struct Error {
    virtual ~Error() = default;
    virtual std::string message() const = 0;
};

struct AgeError : Error {
    int age;
    explicit AgeError(int age) : age(age) {}
    std::string message() const override { return "age " + std::to_string(age) + " is out of range"; }
};

struct EmptyName : Error {
    std::string message() const override { return "name is empty"; }
};

AgeError *check_age(int age) {
    if (age < 0 || age > 150) return new AgeError(age);
    return nullptr;
}

// Converting a null AgeError* to Error* gives a null Error*.
Error *validate(const std::string &name, int age) {
    if (name.empty()) return new EmptyName();
    if (age == 0) return nullptr; // the age is optional
    return check_age(age);
}

int main() {
    Error *err = validate("Ana", 30);
    if (err != nullptr) {
        std::cout << "invalid: " << err->message() << "\n";
        delete err;
    } else {
        std::cout << "valid\n";
    }
}
