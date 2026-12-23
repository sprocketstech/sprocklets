#include <stddef.h>
#include <array>
template <class T, size_t sz>
class CircularBuffer
{

    std::array<T, sz> buffer;
    size_t head;
    size_t tail;
    bool isFull;

public:
    CircularBuffer() : head{0},
                       tail{0},
                       isFull{false}
    {
    }

    void put(T item)
    {
        buffer[head] = item;
        head = (head + 1) % sz;
        if (isFull)
        {
            tail = (tail + 1) % sz;
        }
        isFull = head == tail;
    }

    T get()
    {
        auto result = buffer[tail];
        tail = (tail + 1) % sz;
        isFull = false;
        return result;
    }

    bool empty() const
    {
        return tail == head;
    }

    size_t capacity() const
    {
        return sz;
    }

    size_t size() const
    {
        if (isFull)
            return sz;

        if (head >= tail)
            return head - tail;

        return sz + head - tail;
    }
};