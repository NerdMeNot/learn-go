import java.util.ArrayDeque;
import java.util.concurrent.locks.Condition;
import java.util.concurrent.locks.ReentrantLock;

public class Main {
    // A bounded queue: put waits while it is full, take waits while it is empty.
    // (java.util.concurrent.ArrayBlockingQueue does this for you.)
    static class Queue {
        final ReentrantLock lock = new ReentrantLock();
        final Condition notFull = lock.newCondition();
        final Condition notEmpty = lock.newCondition();
        final ArrayDeque<Integer> items = new ArrayDeque<>();
        final int limit;

        Queue(int limit) { this.limit = limit; }

        void put(int item) throws InterruptedException {
            lock.lock();
            try {
                while (items.size() == limit) notFull.await(); // a loop: check again after waking
                items.add(item);
                notEmpty.signal();
            } finally {
                lock.unlock();
            }
        }

        int take() throws InterruptedException {
            lock.lock();
            try {
                while (items.isEmpty()) notEmpty.await();
                int item = items.remove();
                notFull.signal();
                return item;
            } finally {
                lock.unlock();
            }
        }
    }

    public static void main(String[] args) throws InterruptedException {
        Queue q = new Queue(2);
        long[] sums = new long[2];
        Thread[] threads = new Thread[4];
        for (int p = 0; p < 2; p++) {
            final int id = p;
            threads[p] = new Thread(() -> {
                try { for (int i = 0; i < 50; i++) q.put(id * 100 + i); } catch (InterruptedException e) { }
            });
        }
        for (int c = 0; c < 2; c++) {
            final int id = c;
            threads[2 + c] = new Thread(() -> {
                try { for (int i = 0; i < 50; i++) sums[id] += q.take(); } catch (InterruptedException e) { }
            });
        }
        for (Thread t : threads) t.start();
        for (Thread t : threads) t.join();
        System.out.println("total of the 100 items: " + (sums[0] + sums[1]));
        System.out.println("left in the queue: " + q.items.size());
    }
}
