#include <iostream>
#include <string>
#include <vector>

struct User {
    std::string name;
    int age;
};

// find returns the user with that name, or nullptr when there is none.
User* find(std::vector<User>& users, const std::string& name) {
    for (auto& u : users) {
        if (u.name == name) {
            return &u;
        }
    }
    return nullptr;
}

int main() {
    std::vector<User> users{{"ana", 30}, {"bo", 25}};
    std::cout << "ana is " << find(users, "ana")->age << std::endl;
    std::cout << "cy is " << find(users, "cy")->age << std::endl;
}
