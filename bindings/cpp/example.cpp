#include <iostream>

#include "handyid.hpp"

int main() {
    handyid::Generator generator("42");
    const std::string code = generator.encode(1);
    const std::int64_t slot = generator.decode(code);
    const handyid::ValidationResult checked = generator.validate("  y4PR\n", true);
    std::cout << code << " -> " << slot << "\n";
    std::cout << checked.code << " -> " << checked.slot << "\n";
    std::cout << "alphabet: " << generator.alphabet() << "\n";

    handyid::Generator bounded("42", "", 2, 4);
    const std::string shortCode = bounded.encode(1);
    std::cout << "bounded: " << shortCode << " -> " << bounded.decode(shortCode) << "\n";
    return 0;
}
