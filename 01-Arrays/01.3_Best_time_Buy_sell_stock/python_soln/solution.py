def BesttimmeBuySellstock(prices: list[int])->int:
    min_price = float('inf')
    max_profit=0
    for p in prices:
        if p<min_price:
            min_price=p
        elif p-min_price>max_profit:
            max_profit=p-min_price
    return max_profit
if __name__=="__main__":
    prices=[7,1,5,3,6,4]
    print(BesttimmeBuySellstock(prices)) # Output: 5

    prices=[7,6,4,3,1]
    print(BesttimmeBuySellstock(prices)) # Output: 0