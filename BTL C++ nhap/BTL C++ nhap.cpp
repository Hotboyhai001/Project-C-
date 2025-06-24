#include <string>
#include <vector> // Dùng cho lịch sử giao dịch sau này

// Enum để phân loại loại tài khoản
enum class AccountType {
    Normal,
    Admin
};

class User {
private:
    std::string username;
    std::string hashedPassword; // Mật khẩu sau khi băm
    std::string fullName;
    std::string email;
    std::string phoneNumber;
    std::string address;
    AccountType type; // Phân loại người dùng (thông thường/quản lý)
    std::string walletId; // ID ví điểm thưởng của người dùng này

public:
    // Constructor
    User(const std::string& uname, const std::string& pwd, const std::string& name,
        const std::string& mail, const std::string& phone, const std::string& addr,
        AccountType accType, const std::string& wId)
        : username(uname), hashedPassword(pwd), fullName(name), email(mail),
        phoneNumber(phone), address(addr), type(accType), walletId(wId) {
    }

    // Getters
    std::string getUsername() const { return username; }
    std::string getHashedPassword() const { return hashedPassword; }
    std::string getFullName() const { return fullName; }
    std::string getEmail() const { return email; }
    std::string getPhoneNumber() const { return phoneNumber; }
    std::string getAddress() const { return address; }
    AccountType getType() const { return type; }
    std::string getWalletId() const { return walletId; }

    // Setters (cho các thông tin có thể thay đổi)
    void setHashedPassword(const std::string& newPwd) { hashedPassword = newPwd; }
    void setFullName(const std::string& newName) { fullName = newName; }
    void setEmail(const std::string& newMail) { email = newMail; }
    void setPhoneNumber(const std::string& newPhone) { phoneNumber = newPhone; }
    void setAddress(const std::string& newAddr) { address = newAddr; }
    void setType(AccountType newType) { type = newType; } // Dành cho admin

    // Phương thức để kiểm tra mật khẩu
    bool verifyPassword(const std::string& inputPassword) const {
        // So sánh băm của mật khẩu nhập vào với hashedPassword
        // Cần tích hợp hàm băm ở đây (vd: SHA256)
        // return hashFunction(inputPassword) == hashedPassword;
        return false; // Placeholder
    }
};

#include <string>
#include <vector>
#include <ctime> // For timestamp

class Transaction {
public:
    std::string transactionId; // ID giao dịch duy nhất
    std::string senderWalletId;
    std::string receiverWalletId;
    int amount; // Số điểm chuyển
    time_t timestamp; // Thời gian giao dịch
    std::string status; // Trạng thái: Pending, Completed, Failed, Cancelled

    Transaction(const std::string& tid, const std::string& senderId,
        const std::string& receiverId, int amt)
        : transactionId(tid), senderWalletId(senderId), receiverWalletId(receiverId),
        amount(amt), status("Pending") {
        timestamp = time(0); // Lấy thời gian hiện tại
    }

    // Ghi lại giao dịch vào log
    void logTransaction() const {
        // Implement logging to a file or database
        // std::cout << "Transaction Log: " << transactionId << " from " << senderWalletId
        //           << " to " << receiverWalletId << " Amount: " << amount
        //           << " Status: " << status << std::endl;
    }
};

class Wallet {
private:
    std::string walletId;
    int balance;
    std::vector<Transaction> transactionHistory; // Lịch sử giao dịch của ví này

public:
    Wallet(const std::string& wId, int initialBalance = 0)
        : walletId(wId), balance(initialBalance) {
    }

    std::string getWalletId() const { return walletId; }
    int getBalance() const { return balance; }

    void deposit(int amount) {
        if (amount > 0) {
            balance += amount;
            // Ghi nhận giao dịch nạp tiền (có thể là giao dịch từ ví tổng)
        }
    }

    bool withdraw(int amount) {
        if (amount > 0 && balance >= amount) {
            balance -= amount;
            return true;
        }
        return false; // Không đủ số dư
    }

    void addTransaction(const Transaction& tx) {
        transactionHistory.push_back(tx);
    }

    const std::vector<Transaction>& getTransactionHistory() const {
        return transactionHistory;
    }
};

// Ví tổng (có thể là một biến toàn cục hoặc thuộc tính của hệ thống)
#include <iostream>

int main() {
    // Demo tạo user, wallet, và thực hiện giao dịch đơn giản
    User user1("user1", "hashedpwd1", "Nguyen Van A", "a@gmail.com", "0123456789", "Hanoi", AccountType::Normal, "WALLET001");
    Wallet wallet1("WALLET001", 1000);
    Wallet wallet2("WALLET002", 500);

    std::cout << "User: " << user1.getFullName() << ", Wallet ID: " << user1.getWalletId() << std::endl;
    std::cout << "Wallet1 Balance: " << wallet1.getBalance() << std::endl;
    std::cout << "Wallet2 Balance: " << wallet2.getBalance() << std::endl;

    // Thực hiện chuyển 200 điểm từ wallet1 sang wallet2
    int transferAmount = 200;
    if (wallet1.withdraw(transferAmount)) {
        wallet2.deposit(transferAmount);
        Transaction tx("TX001", wallet1.getWalletId(), wallet2.getWalletId(), transferAmount);
        wallet1.addTransaction(tx);
        wallet2.addTransaction(tx);
        std::cout << "Transfer successful! " << transferAmount << " points transferred." << std::endl;
    }
    else {
        std::cout << "Transfer failed: insufficient balance." << std::endl;
    }

    std::cout << "Wallet1 Balance: " << wallet1.getBalance() << std::endl;
    std::cout << "Wallet2 Balance: " << wallet2.getBalance() << std::endl;

    return 0;
}